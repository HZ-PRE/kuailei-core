package ray2sing_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"github.com/HZ-PRE/ray2sing/ray2sing"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
	"net/url"
	"strings"
	"testing"
)

func TestVLEXImport(t *testing.T) {
	const link = "vlex://AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8%3D@127.0.0.1:443?sni=primary.example&pbk=jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0&sid=abcd"
	ctx := include.Context(context.Background())
	raw := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0xfb, 0xff}, 16))
	replace := func(s string) string { return "vlex://" + url.User(s).String() + link[strings.IndexByte(link, '@'):] }
	valid, e := ray2sing.VlexSingbox(replace(raw))
	if e != nil || valid.Options.(*option.VLEXOutboundOptions).Passwd != raw {
		t.Fatal("encoded key did not round-trip")
	}
	for _, bad := range []string{"", "45e94a34-402f-43ee-a9fa-b61d4b9321a3", raw[:43]} {
		if _, e := ray2sing.VlexSingbox(replace(bad)); e == nil || (bad != "" && strings.Contains(e.Error(), bad)) {
			t.Fatal("bad link credential accepted or exposed")
		}
	}
	encoded, err := ray2sing.Ray2Singbox(ctx, link+"&backup_port=8443&backup_path=%2Fapp#Test", false)
	if err != nil {
		t.Fatal(err)
	}
	var parsed option.Options
	if err = parsed.UnmarshalJSONContext(ctx, encoded); err != nil {
		t.Fatal(err)
	}
	o := parsed.Outbounds[0].Options.(*option.VLEXOutboundOptions)
	if o.Passwd != "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=" || o.ServerName != "primary.example" || o.Backup == nil || o.Backup.ServerPort != 8443 || o.Backup.Path != "/app" || o.Validate() != nil {
		t.Fatal("lost backup on round trip")
	}
	for _, extra := range []string{"&backup_uuid=old", "&insecure=true", "&sid=ff", "&backup=example.org&backup_path=%2Fapp", "&backup_sni=other.example&backup_path=%2Fapp", "&detour=other"} {
		if _, err = ray2sing.GenerateConfigLite(link+extra, false); err == nil {
			t.Errorf("accepted %s", extra)
		}
	}
}
