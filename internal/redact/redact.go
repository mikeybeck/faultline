package redact

import (
	"regexp"
	"strings"
)

// Placeholder replaces redacted secret material in displayed text.
const Placeholder = "[redacted]"

var (
	// bearer / basic auth headers and common token prefixes
	bearerRe = regexp.MustCompile(`(?i)\b(Authorization:\s*(?:Bearer|Basic)\s+)([^\s"'\\]+)`)
	// env-style assignments: API_KEY=..., SECRET: ...
	envAssignRe = regexp.MustCompile(`(?i)\b([A-Z][A-Z0-9_]*(?:SECRET|TOKEN|PASSWORD|PASSWD|API_?KEY|APIKEY|AUTH_?TOKEN|CREDENTIAL|PRIVATE_?KEY)|API_KEY|APIKEY|SECRET|TOKEN|PASSWORD)\s*[=:]\s*([^\s"'\\,;&]+)`)
	// JSON-ish "password":"…" / "apiKey":"…"
	jsonSecretRe = regexp.MustCompile(`(?i)("(?:password|passwd|secret|token|api[_-]?key|access[_-]?token|refresh[_-]?token|authorization|client[_-]?secret)"\s*:\s*")([^"]*)(")`)
	// URL query secrets
	querySecretRe = regexp.MustCompile(`(?i)([?&](?:token|access_token|refresh_token|api_key|apikey|key|password|secret|auth)=)([^&\s"'\\]+)`)
	// Stripe-like / GitHub / Slack style tokens
	knownTokenRe = regexp.MustCompile(`\b((?:sk|pk|rk)_live_[A-Za-z0-9]{16,}|(?:sk|pk)_test_[A-Za-z0-9]{16,}|ghp_[A-Za-z0-9]{20,}|gho_[A-Za-z0-9]{20,}|xox[baprs]-[A-Za-z0-9-]{10,}|AKIA[0-9A-Z]{16})\b`)
	// long base64-ish blobs after secret-ish words
	pemBlockRe = regexp.MustCompile(`(?s)(-----BEGIN (?:RSA )?PRIVATE KEY-----)(.*?)(-----END (?:RSA )?PRIVATE KEY-----)`)
)

// String redacts likely secrets while keeping surrounding structure readable.
func String(s string) string {
	if s == "" {
		return s
	}
	out := s
	out = bearerRe.ReplaceAllString(out, "${1}"+Placeholder)
	out = envAssignRe.ReplaceAllString(out, "${1}="+Placeholder)
	out = jsonSecretRe.ReplaceAllString(out, "${1}"+Placeholder+"${3}")
	out = querySecretRe.ReplaceAllString(out, "${1}"+Placeholder)
	out = knownTokenRe.ReplaceAllString(out, Placeholder)
	out = pemBlockRe.ReplaceAllString(out, "${1}\n"+Placeholder+"\n${3}")
	return out
}

// Strings redacts each non-empty string in place (new slice).
func Strings(in []string) []string {
	if len(in) == 0 {
		return in
	}
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = String(s)
	}
	return out
}

// Changed reports whether redaction altered the text.
func Changed(original, redacted string) bool {
	return original != redacted
}

// HasSecret is a cheap heuristic for UI hints.
func HasSecret(s string) bool {
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	if strings.Contains(lower, "authorization:") || strings.Contains(lower, "begin rsa private key") {
		return true
	}
	return String(s) != s
}
