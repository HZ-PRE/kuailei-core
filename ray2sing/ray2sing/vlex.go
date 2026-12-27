package ray2sing

import (
	"errors"
	"net/url"
	"strconv"

	"github.com/sagernet/sing-box/option"
)

// VLEX links have a closed set of fields so a misspelled security or backup
// setting is rejected instead of silently changing the connection policy.
func VlexSingbox(raw string) (*option.Outbound, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "vlex" || u.User == nil || u.Path != "" {
		return nil, errors.New("invalid vlex URL")
	}
	if _, hasPassword := u.User.Password(); hasPassword {
		return nil, errors.New("unexpected password")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, errors.New("invalid query")
	}
	backup := false
	for key, values := range q {
		if len(values) != 1 || values[0] == "" {
			return nil, errors.New("empty or duplicate vlex field")
		}
		switch key {
		case "sni", "pbk", "sid":
		case "backup_port", "backup_path":
			backup = true
		default:
			return nil, errors.New("unknown vlex field")
		}
	}
	port := func(s string) uint16 {
		if s == "" {
			return 443
		}
		n, err := strconv.ParseUint(s, 10, 16)
		if err != nil {
			return 0
		}
		return uint16(n)
	}
	o := &option.VLEXOutboundOptions{
		ServerOptions: option.ServerOptions{Server: u.Hostname(), ServerPort: port(u.Port())},
		Passwd:        u.User.Username(), ServerName: q.Get("sni"), PublicKey: q.Get("pbk"), ShortID: q.Get("sid"),
	}
	if backup {
		o.Backup = &option.VLEXBackupOptions{
			ServerPort: port(q.Get("backup_port")),
			Path:       q.Get("backup_path"),
		}
	}
	if err := o.Validate(); err != nil {
		return nil, err
	}
	return &option.Outbound{Type: "vlex", Tag: u.Fragment, Options: o}, nil
}
