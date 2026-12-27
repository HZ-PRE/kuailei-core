package config

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/include"
	"github.com/sagernet/sing-box/option"
)

func TestAPIDirectBeforeBusinessRoutingAndDNS(t *testing.T) {
	ctx := include.Context(context.Background())
	content := `{"outbounds":[{"type":"vlex","tag":"node","server":"127.0.0.1","server_port":443,"passwd":"AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI=","server_name":"example.com","public_key":"jNXHt1yRo0vDuchQlIP6Z0ZvjT3KtzVI-T4E7RoLJS0","short_id":"abcd"}],"route":{"rules":[{"domain":["api.example"],"action":"reject"}]}}`
	for _, mode := range []string{"rule", "global"} {
		for _, full := range []bool{false, true} {
			opts := DefaultSdmOptions()
			opts.RoutingMode = mode
			opts.EnableFullConfig = full
			opts.EnableFakeDNS = true
			opts.BlockAds = true
			opts.DirectDnsAddress = "192.0.2.53"
			opts.IPv6Mode = option.DomainStrategy(C.DomainStrategyIPv4Only)
			if err := json.Unmarshal([]byte(`{"api-direct-hosts":[" API.Example. ","api.example","backup.example","192.0.2.1","[2001:db8::1]","","bad/path","*.example"]}`), opts); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				built, err := BuildConfig(ctx, opts, &ReadOptions{Content: content})
				if err != nil {
					t.Fatal(err)
				}
				if built.Route.Rules[0].DefaultOptions.Action != C.RuleActionTypeSniff || built.Route.Rules[1].DefaultOptions.Action != C.RuleActionTypeHijackDNS || built.Route.Rules[2].DefaultOptions.IPVersion != 6 {
					t.Fatal("lost sniff, DNS hijack or disabled IPv6 policy")
				}
				rule := built.Route.Rules[3].DefaultOptions
				if rule.Action != C.RuleActionTypeRoute || rule.RouteOptions.Outbound != OutboundDirectTag || len(rule.DomainSuffix) != 0 ||
					!reflect.DeepEqual([]string(rule.Domain), []string{"api.example", "backup.example"}) ||
					!reflect.DeepEqual([]string(rule.IPCIDR), []string{"192.0.2.1/32", "2001:db8::1/128"}) {
					t.Fatalf("wrong API rule: %+v", rule)
				}
				dns := built.DNS.Rules[0].DefaultOptions
				if dns.RouteOptions.Server != DNSDirectTag || !reflect.DeepEqual(dns.Domain, rule.Domain) {
					t.Fatalf("API DNS must precede blocking/fake DNS: %+v", dns)
				}
				foundDirectDNS := false
				for _, server := range built.DNS.Servers {
					if server.Tag == DNSDirectTag {
						remote, ok := server.Options.(*option.RemoteDNSServerOptions)
						if !ok || remote.Server != opts.DirectDnsAddress {
							t.Fatalf("direct DNS ignored the app's configured address: %+v", server)
						}
						foundDirectDNS = true
					}
				}
				if !foundDirectDNS || built.Route.DefaultDomainResolver.Server != DNSDirectTag {
					t.Fatal("direct routes must use the shared direct DNS resolver")
				}
				count := 0
				for _, r := range built.Route.Rules {
					if len(r.DefaultOptions.Domain) > 0 && r.DefaultOptions.Domain[0] == "api.example" && r.DefaultOptions.RouteOptions.Outbound == OutboundDirectTag {
						count++
					}
				}
				if count != 1 {
					t.Fatalf("duplicate API rule after repeated build: %d", count)
				}
			}
		}
	}
}

func TestEmptyAPIHostsDoNotAddMatchAllRule(t *testing.T) {
	options := &option.Options{}
	addAPIDirectRules(options, &SdmOptions{APIDirectHosts: []string{"", " ", "https://invalid/path", "*.example"}})
	if options.Route != nil || options.DNS != nil {
		t.Fatal("empty hosts mutated config")
	}
}
