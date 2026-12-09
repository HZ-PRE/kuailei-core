package config

import (
	"net/netip"
	"strings"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
)

// Applied to the final generated config, never the encrypted server profile.
// Keep sniff/DNS hijack/IPv6 policy first, ahead of business/global routing.
func addAPIDirectRules(options *option.Options, opts *SdmOptions) {
	var domains, ips []string
	seen := make(map[string]bool, len(opts.APIDirectHosts))
	for _, raw := range opts.APIDirectHosts {
		host := strings.ToLower(strings.TrimSuffix(strings.Trim(strings.TrimSpace(raw), "[]"), "."))
		if host == "" || seen[host] {
			continue
		}
		seen[host] = true
		if ip, err := netip.ParseAddr(host); err == nil {
			ips = append(ips, netip.PrefixFrom(ip, ip.BitLen()).String())
		} else if !strings.ContainsAny(host, ":/\\* \t\r\n@?#") {
			domains = append(domains, host)
		}
	}
	if len(domains) == 0 && len(ips) == 0 {
		return
	}
	rule := option.Rule{
		Type: C.RuleTypeDefault,
		DefaultOptions: option.DefaultRule{
			RawDefaultRule: option.RawDefaultRule{Domain: domains, IPCIDR: ips},
			RuleAction: option.RuleAction{Action: C.RuleActionTypeRoute,
				RouteOptions: option.RouteActionOptions{Outbound: OutboundDirectTag}},
		},
	}
	index := 2 // Generated sniff and DNS hijack rules.
	if opts.IPv6Mode == option.DomainStrategy(C.DomainStrategyIPv4Only) {
		index++
	}
	options.Route.Rules = append(options.Route.Rules, option.Rule{})
	copy(options.Route.Rules[index+1:], options.Route.Rules[index:])
	options.Route.Rules[index] = rule
	if len(domains) > 0 {
		dnsRule := option.DNSRule{
			Type: C.RuleTypeDefault,
			DefaultOptions: option.DefaultDNSRule{
				RawDefaultDNSRule: option.RawDefaultDNSRule{Domain: domains},
				DNSRuleAction: option.DNSRuleAction{Action: C.RuleActionTypeRoute,
					RouteOptions: option.DNSRouteActionOptions{Server: DNSDirectTag, Strategy: opts.DirectDnsDomainStrategy}},
			},
		}
		options.DNS.Rules = append([]option.DNSRule{dnsRule}, options.DNS.Rules...)
	}
}
