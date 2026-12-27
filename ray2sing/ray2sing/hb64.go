package ray2sing

import (
	"encoding/base64"
	"strings"
)

func decodeSubscription(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "#") || strings.HasPrefix(raw, "//") {
		return raw
	}
	for _, enc := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if data, err := enc.DecodeString(strings.TrimRight(raw, "=")); err == nil {
			return string(data)
		}
	}
	return raw
}
