# VLEX 双端接入

VLEX 是独立的节点类型，线上使用标准 VLESS。主路走 TCP、REALITY 和 Vision，备路走 HTTP/2 和 XHTTP stream-one，默认使用 HTTPS。两条线路都支持 TCP 和 XUDP。只配主路时省略整个 `backup` 对象。无需 WinDivert。

## 和现有协议共存

- 新客户端仅接受 VLEX 和 SS+。先从客户端订阅移除所有旧 VLESS 节点，混合旧节点的配置会整份拒绝。服务端原有端口和用户可供旧客户端继续使用。可以为同一 NodeID 分配两个未占用的端口。不要给旧节点增加 `VlexConfig`。如果只使用主路，只需一个新节点。
- 先在独立 XrayR 实例验证，再向支持 `vlex` 的客户端下发新节点。旧客户端会拒绝未知类型。订阅应按客户端能力分组，避免整份订阅被拒绝。
- 下线时先从订阅移除 VLEX 节点及对应的分组引用，再停用它的两个监听。已有连接不会在主备间迁移。
- 面板只通过按节点鉴权的 HTTPS 节点接口向 XrayR 提供 REALITY 私钥和备路 TLS 证书、私钥。禁止将私钥写入日志或客户端订阅。下方使用示例域名和占位值，部署前替换。

## 用户凭证

VLEX 只接受 `passwd`。面板向服务端用户列表和对应用户的客户端节点下发相同的 44 字符标准 Base64 文本，原始值为 32 字节安全随机数，末尾保留一个 `=`。可直接复用该用户现有的 SS+ 密钥。每位用户独立生成，禁止使用全零密钥、登录密码、哈希文本或示例密钥。主备共用顶层凭证，备路对象不接收凭证。独立双节点也要同步同一份用户密钥。

两端用 HKDF-SHA256 派生 16 字节认证值。输入为解码后的密钥，salt 为空，info 为 ASCII `vlex/v1/user-id`，输出按原始字节使用。原始密钥不会写入代理请求。派生值本身可用于认证，请保护管理接口、订阅、导入链接和本地缓存。HTTP 明文链路及终止 TLS 的中间节点可读取该值。复用密钥时，一旦原始密钥泄露，应同时轮换 SS+ 和 VLEX 的凭证。

本次为不兼容更新。移除订阅的 `uuid`、`backup.uuid` 和链接参数 `backup_uuid`，旧值不能直接改名复用。同步升级 XrayR 和客户端内核，更新用户接口与订阅的 HTTP ETag，并刷新客户端缓存。凭证轮换后新连接按新值认证。不要把用户密钥放到节点公共配置中。

## 面板控制备路协议

通过两个字段分别控制 XrayR 的监听方式和客户端的连接方式。只接受小写 `http`、`https`，省略或空字符串按 `https` 处理。不会根据端口推断协议，HTTPS 证书校验失败不会转为 HTTP。

| 场景 | XrayR 节点接口 data.backupScheme | 客户端订阅 data.nodes[].backup.scheme |
| --- | --- | --- |
| HTTPS 直连或全程 HTTPS | https | https |
| 可信网络内的 HTTP 直连 | http | http |
| 代理终止 TLS，明文回源 | http | https |

HTTP 使用明文 HTTP/2（h2c，直接发送 HTTP/2 连接前言）。备路仍使用 XHTTP stream-one，需要双向流式转发。使用 CDN 或反向代理时，先验证其回源协议、请求缓冲和长连接支持。两段的端口可以不同。备路直接使用节点顶层的 `server_name` 解析连接地址、设置 HTTP Host，并在 HTTPS 下发送 SNI 和校验证书。HTTP 会暴露派生认证值、目标和未加密的业务内容，仅用于可信链路。即便客户端使用 HTTPS，终止 TLS 的代理也能读取这些信息。

HTTP 监听无需证书。可在切换至 HTTPS 前通过节点接口预先下发证书。切换协议时更新节点接口的 HTTP ETag 和订阅 etag，客户端刷新订阅后生效。单节点模式下，同端口改协议会重建备路监听，旧备路会话需重连，主路保持运行。切换前先升级客户端和 XrayR。

## 客户端

客户端通过 `POST /app/togo/jdtos` 请求节点，沿用账号接口的 Bearer 令牌和加密封装，请求明文为 `{}`。下面展示响应解密后的 `data` 对象，外层包含 `code: 200`。HTTP 200 和 304 均通过响应头返回 `ETag`，每次调整节点或元数据时更新。客户端用 `If-None-Match` 校验缓存。直接传给 Go 内核时，`nodes` 对应 `outbounds`，`rules` 对应 `route.rules`。主路的 `public_key` 是 32 字节 X25519 公钥的无填充 Base64URL，`short_id` 是 1 至 8 字节的十六进制编码。两条路使用不同的服务地址或端口，主备共用顶层 passwd。

```json
{
  "rules": [],
  "nodes": [
    {
      "type": "vlex",
      "tag": "VLEX-01",
      "server": "primary.example.com",
      "server_port": 443,
      "passwd": "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=",
      "server_name": "edge.example.com",
      "public_key": "<REALITY_PUBLIC_KEY>",
      "short_id": "8a17",
      "backup": {
        "scheme": "https",
        "server_port": 8443,
        "path": "/stream"
      }
    }
  ]
}
```

启用备路时，顶层 `server_name` 必须解析到备路入口，服务端节点接口仅下发一个 `serverName`，它同时用于主路 REALITY、备路 HTTP Host 和面板下发证书的域名校验。主路仍连接 `server:server_port`。示例中 `edge.example.com` 指向备路，`dest` 指向支持该域名的 TLS 源站，避免回连主路监听端口。迁移时从订阅移除 `backup.server` 和 `backup.server_name`，更新 HTTP ETag 后刷新订阅。

`ray2sing` 另支持 `vlex://<URL编码的passwd>@host:443?sni=...&pbk=...&sid=...&backup_port=8443&backup_path=%2Fstream#name`，端口缺省为 443。备路复用 `sni`，链接导入仍使用 HTTPS。对用户信息段做 URL 百分号编码，例如将 / 编码为 %2F，+ 编码为 %2B，= 编码为 %3D。HTTP 通过面板 JSON 的 backup.scheme 显式启用。

## 服务端 XrayR

单节点模式下，NewXboard 通过受保护的节点接口将完整配置下发给 XrayR。客户端订阅单独生成，禁止透传节点接口响应。

| XrayR 的 data 字段 | 客户端订阅字段 |
| --- | --- |
| outPort | server_port，经过中转时填客户端可达端口 |
| dest | 仅服务端使用 |
| serverName | 顶层 server_name，主备共用 |
| shortId | short_id |
| privateKey | 只发送对应的 public_key |
| fullchain、privkey | 仅服务端使用，客户端订阅省略这两个字段 |
| backupEnable | false 时省略整个 backup 对象，true 时提供完整对象 |
| backupPort、backupScheme | backup.server_port、backup.scheme，以客户端实际访问入口为准 |
| backupPath | backup.path |

节点接口的 `data.fullchain` 和 `data.privkey` 分别包含完整 PEM 证书链和匹配的 PEM 私钥。XrayR 保存至 `/etc/XrayR/cert/<NodeID>/fullchain.pem` 和同目录的 `privkey.pem`，HTTPS 监听从本地读取。省略任一字段或字段为空时保留已有文件。只轮换证书时更新节点接口的 HTTP ETag 即可，无需刷新客户端订阅。

主备复用同一用户。节点接口的 backupEnable 为布尔值，省略时按 backupPort 是否非零判断。切换时更新节点接口的 HTTP ETag 和客户端订阅 etag。

以下是旧双节点示例。面板要能处理 `type=vlex` 的 node、users 查询和 status、online、traffic 上报。node 的 `data.outPort` 分别是 443 和 8443，users 的 `data` 为用户数组，每项包含正整数 `id` 和标准 Base64 格式的 32 字节密钥 `passwd`，保持同一节点内唯一。两个节点各自同步、计费和限速，跨节点配额合并由面板处理。其他已有 VLESS 适配器可以在新节点上显式指定角色。NewXboard 的其他节点仍沿用原有的 `ss` 请求类型。

```yaml
Nodes:
  - PanelType: NewXboard
    ApiConfig:
      ApiHost: "https://panel.example.com"
      ApiKey: "<PANEL_KEY>"
      NodeID: 101
      NodeType: vlex
    ControllerConfig:
      ListenIP: "0.0.0.0"
      UpdatePeriodic: 60
      VlexConfig:
        Role: primary
      EnableREALITY: true
      REALITYConfigs:
        Dest: "origin.example.com:443"
        ServerNames: ["edge.example.com"]
        PrivateKey: "<REALITY_PRIVATE_KEY>"
        ShortIds: ["8a17"]
        Show: false
  - PanelType: NewXboard
    ApiConfig:
      ApiHost: "https://panel.example.com"
      ApiKey: "<PANEL_KEY>"
      NodeID: 102
      NodeType: vlex
    ControllerConfig:
      ListenIP: "0.0.0.0"
      UpdatePeriodic: 60
      VlexConfig:
        Role: backup
        Host: "edge.example.com"
        Path: "/stream"
      CertConfig:
        CertMode: file
        CertFile: "/etc/xrayr/backup/fullchain.pem"
        KeyFile: "/etc/xrayr/backup/privkey.pem"
```

主路 Dest 应指向可达的 TLS 源站，避免回连本节点。使用 HTTPS 时备路证书必须在客户端信任链中，证书需覆盖顶层 `server_name`。禁止链式代理、跳过证书验证及混用 SS+。

## 切换及资源

仅使用主路时，默认拨号超时 4 秒，握手超时 5 秒。配置备用线路后，主路拨号与握手共享默认 3 秒预算，显式设置 `connect_timeout` 可调整预算。调用方剩余时间至少为 750 毫秒时，主路最多使用其三分之二，为备用线路保留时间。调用方提前取消或到期时立即停止。仅 VLESS 请求写出前的连接、解析、超时或断流等网络错误允许尝试备用。证书验证错误、明确的 REALITY 验证错误、调用者取消均不会触发重试。对端直接断开可能表现为网络错误。不会重放已经写出的业务数据。用户认证被拒、HTTP 状态错误或已建立的流中断由上层处理。

TCP 和 XUDP 分别记录失败状态。主路失败后立即尝试备用，连续失败时依次等 5、15、30、60 秒才允许下一次主路探测。冷却期间，新请求直接使用备用。到期后仅由一个新请求探测，其他请求仍走备用。主路恢复后重置冷却。每种流量在新网络上最多同时发起 4 次初始主路握手，首次成功后解除限制。备用建连失败或收到 HTTP 错误时，下一次请求可以重新尝试主路。没有后台轮询。

首次需要备用时才创建 HTTP/2 连接池，只支持 XHTTP `stream-one`。读写超时只作用于单条流。移动端空闲连接在 45 秒后回收，桌面端为 90 秒。主路恢复后提前回收空闲连接，已建立的流继续使用。网络接口变化会重置冷却状态并关闭旧网络的备用连接池。故障切换只覆盖尚未写入业务数据的新连接，已有连接断开时由应用重连。主路和备用若共用服务器或上游，仍可能同时不可用。

同一节点的备用 TCP 与 XUDP 共用 HTTP/2 连接池和只读的帧客户端。拨号上下文只控制建连，成功后由流自身的截止时间、关闭操作或连接池关闭控制生命周期。切换网络时只复用只读帧配置，旧连接的延迟错误不会清除新网络的冷却记录。

## 本地核验

从本地 XrayR 目录构建服务端，运行 `go test -count=1 -run '^TestVLEX' ./api/newXboard ./service/controller`。完整离线检查见服务端 `scripts/verify.ps1`，不会访问线上面板和 ACME 服务。

在客户端 `sdm-sing-box` 目录运行下列 PowerShell 命令。互通与基准使用本机临时面板、TLS 源站和回显服务，未设置环境变量时自动跳过需要服务端进程的测试。

```powershell
$env:VLEX_XRAYR = 'F:\path\to\XrayR.exe'
$tags = 'with_gvisor,with_quic,with_utls,with_clash_api,with_purego'
go test -tags $tags -ldflags=-checklinkname=0 -count=1 -v ./protocol/vlex
go -C replace/sing-vless test -race -tags $tags -count=1 ./...
go test -race -tags $tags -ldflags=-checklinkname=0 -count=1 ./protocol/vlex ./protocol/ssplus ./protocol/group/balancer ./transport/v2rayxhttp
go test -tags $tags -ldflags=-checklinkname=0 -run '^$' -bench '^BenchmarkVLEX$' -benchmem -count=3 ./protocol/vlex
```

基准使用 REALITY/Vision 主路测量客户端建连并回显 1 KiB、长连接每次双向回显 64 KiB。B/op 表示测试进程每次操作的分配总量。服务端进程常驻内存、实际公网质量和可用性需要在部署环境另测。
