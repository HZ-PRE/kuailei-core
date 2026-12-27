package ray2sing

import (
	"encoding/base64"
	"testing"
)

func TestRemovedLinksAreNeverSilentlyImported(t *testing.T) {
	const valid = "vlex://AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8%3D@127.0.0.1:443?sni=primary.example&pbk=jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0&sid=abcd#retained"
	for _, scheme := range []string{"vless", "svless", "ss", "ssr", "vmess", "trojan", "hysteria", "hy2", "hysteria2", "tuic", "ssh", "naive", "socks", "http", "https", "wireguard", "wg", "warp", "awg", "xvless", "xvmess", "mieru", "psiphon", "dnstt"} {
		t.Run(scheme, func(t *testing.T) {
			removed := scheme + "://test@127.0.0.1:443"
			for _, text := range []string{removed, valid + "\n" + removed, removed + "\n" + valid} {
				for _, input := range []string{text, base64.StdEncoding.EncodeToString([]byte(text))} {
					out, err := GenerateConfigLite(input, false)
					if err == nil || out != nil {
						t.Fatal("removed protocol was silently accepted")
					}
				}
			}
		})
	}
}

func TestVLEXImportOrder(t *testing.T) {
	const link = "vlex://AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8%3D@127.0.0.1:443?sni=primary.example&pbk=jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0&sid=abcd"
	input := link + "#first\n" + link + "#second"
	for _, text := range []string{input, base64.StdEncoding.EncodeToString([]byte(input))} {
		result, err := GenerateConfigLite(text, false)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Outbounds) != 2 || result.Outbounds[0].Tag != "first § 0" || result.Outbounds[1].Tag != "second § 1" {
			t.Fatal("VLEX import order changed")
		}
	}
}
