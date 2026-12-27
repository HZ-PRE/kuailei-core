package config

import (
	"context"
	"testing"

	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
)

func TestServerBalancerStrategySurvivesBuild(t *testing.T) {
	ctx := include.Context(context.Background())
	content := `{"outbounds":[
{"type":"vlex","tag":"node","server":"127.0.0.1","server_port":443,"passwd":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","server_name":"example.com","public_key":"jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0","short_id":"abcd"},
{"type":"balancer","tag":"region","outbounds":["node"],"strategy":"lowest-delay","tolerance":1,"delay_acceptable_ratio":2,"interrupt_exist_connections":true}]}`
	opts := DefaultSdmOptions()
	opts.BalancerStrategy = "round-robin"
	normalized, err := ParseConfigBytes(ctx, &ReadOptions{Content: content}, true, opts, false)
	if err != nil {
		t.Fatal(err)
	}
	built, err := BuildConfig(ctx, opts, &ReadOptions{Content: string(normalized)})
	if err != nil {
		t.Fatal(err)
	}
	found, foundAuto := false, false
	for _, out := range built.Outbounds {
		if out.Tag == OutboundRoundRobinTag {
			group, ok := out.Options.(*option.BalancerOutboundOptions)
			if !ok || group.Strategy != "failover" || group.Tolerance != 0 || group.InterruptExistConnections {
				t.Fatalf("automatic group must use ordered failover: %#v", out.Options)
			}
			if len(group.Outbounds) != 2 || group.Outbounds[0] != "node" || group.Outbounds[1] != "region" {
				t.Fatalf("server order changed: %v", group.Outbounds)
			}
			foundAuto = true
		}
		if out.Tag != "region" {
			continue
		}
		group, ok := out.Options.(*option.BalancerOutboundOptions)
		if !ok || group.Strategy != "lowest-delay" || !group.InterruptExistConnections || group.Tolerance != 1 || group.DelayAcceptableRatio != 2 {
			t.Fatalf("server group options changed: %#v", out.Options)
		}
		found = true
	}
	if !found {
		t.Fatal("server group missing")
	}
	if !foundAuto {
		t.Fatal("automatic group missing")
	}
}
