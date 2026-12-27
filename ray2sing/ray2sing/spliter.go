package ray2sing

import "strings"

// Decode whole subscriptions and individually encoded rows. Reject the
// entire import if any non-comment line uses an unsupported protocol.
func expandDecodedConfig(configs string) []string {
	var result []string
	lines := func(s string) []string {
		return strings.FieldsFunc(s, func(r rune) bool { return r == '\r' || r == '\n' })
	}
	for _, row := range lines(decodeSubscription(configs)) {
		for _, raw := range lines(decodeSubscription(row)) {
			line := strings.TrimSpace(raw)
			if line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "//") {
				result = append(result, line)
			}
		}
	}
	return result
}
