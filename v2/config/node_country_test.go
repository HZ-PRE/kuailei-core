package config

import (
	"context"
	"github.com/sagernet/sing-box/include"
	"testing"
)

func TestNodeCountrySurvivesParseAndBuild(t *testing.T) {
	ctx := include.Context(context.Background())
	content := `{"outbounds":[
 {"type":"vlex","tag":"vlex-node","country_code":" sg ","server":"127.0.0.1","server_port":443,"passwd":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","server_name":"example.com","public_key":"jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0","short_id":"abcd"},
 {"type":"ssplus","tag":"ss-node","country_code":"JP","server":"127.0.0.1","server_port":443,"method":"aes-256-gcm","user_id":1,"key":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","iv_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="},
 {"type":"vlex","tag":"no-country","country_code":"invalid","server":"127.0.0.1","server_port":443,"passwd":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","server_name":"example.com","public_key":"jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0","short_id":"abcd"},
 {"type":"balancer","tag":"香港","country_code":" hk ","strategy":"lowest-delay","outbounds":["ss-node","vlex-node"]}]}`
	for _, enabled := range []bool{false, true} {
		opts := DefaultSdmOptions()
		opts.EnableNodeIPInfo = enabled
		normalized, err := ParseConfigBytes(ctx, &ReadOptions{Content: content}, true, opts, false)
		if err != nil {
			t.Fatal(err)
		}
		built, err := BuildConfig(ctx, opts, &ReadOptions{Content: string(normalized)})
		if err != nil {
			t.Fatal(err)
		}
		countries := map[string]string{}
		for _, node := range built.Outbounds {
			countries[node.Tag] = node.CountryCode
		}
		if countries["vlex-node"] != "SG" || countries["ss-node"] != "JP" || countries["no-country"] != "" || countries["香港"] != "HK" {
			t.Fatalf("country lost: %v", countries)
		}
		if built.Experimental.Monitoring.EnableNodeIPInfo != enabled {
			t.Fatal("IP permission lost")
		}
	}
}
