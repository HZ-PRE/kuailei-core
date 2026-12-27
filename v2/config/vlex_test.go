package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
)

func TestVLEXMixedProfile(t *testing.T) {
	ctx := include.Context(t.Context())
	const old = `{"type":"vless","tag":"legacy","server":"127.0.0.1","server_port":443,"uuid":"00000000-0000-4000-8000-000000000001"}`
	const retained = `{"type":"ssplus","tag":"existing","server":"127.0.0.1","server_port":444,"method":"aes-256-gcm","user_id":1,"key":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","iv_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}`
	const extra = `,{"type":"vlex","tag":"new","server":"127.0.0.1","server_port":445,"passwd":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","server_name":"example.com","short_id":"beef","public_key":"jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0","backup":{"scheme":"http","server_port":8443,"path":"/edge"}}`
	build := func(nodes string) map[string]option.Outbound {
		t.Helper()
		opts := DefaultSdmOptions()
		raw, err := ParseConfigBytes(ctx, &ReadOptions{Content: `{"outbounds":[` + nodes + `]}`}, true, opts, false)
		if err != nil {
			t.Fatal(err)
		}
		built, err := BuildConfig(ctx, opts, &ReadOptions{Content: string(raw)})
		if err != nil {
			t.Fatal(err)
		}
		result := map[string]option.Outbound{}
		for _, n := range built.Outbounds {
			result[n.Tag] = n
		}
		return result
	}
	before, after := build(retained), build(retained+extra)
	for _, invalid := range []string{
		strings.Replace(extra, `"passwd"`, `"uuid"`, 1),
		strings.Replace(extra, `"backup":{`, `"backup":{"uuid":"removed",`, 1),
		strings.Replace(extra, `"backup":{`, `"backup":{"passwd":"removed",`, 1),
	} {
		_, err := ParseConfigBytes(ctx, &ReadOptions{Content: `{"outbounds":[` + retained + invalid + ` ]}`}, true, DefaultSdmOptions(), false)
		if err == nil {
			t.Fatal("removed credential field accepted")
		}
	}
	if before["existing"].Type == "" || !reflect.DeepEqual(before["existing"], after["existing"]) {
		t.Error("SS+ changed in mixed profile")
	}
	if _, err := ParseConfigBytes(ctx, &ReadOptions{Content: `{"outbounds":[` + old + extra + `]}`}, true, DefaultSdmOptions(), false); err == nil {
		t.Error("mixed VLESS and VLEX profile accepted")
	}
	v, ok := after["new"].Options.(*option.VLEXOutboundOptions)
	if !ok || v.Passwd != "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=" || v.ServerName != "example.com" || v.Backup == nil || v.Backup.ServerPort != 8443 || v.Backup.Scheme != "http" || v.Backup.Path != "/edge" || v.Validate() != nil {
		t.Fatal("lost VLEX security or backup configuration")
	}
}
