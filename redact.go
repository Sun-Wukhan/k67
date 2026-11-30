package main

import "regexp"

// Redact removes secret-shaped material locally, before anything
// could be sent to an AI provider. Secrets values are never in
// scope for K67 at all; this is the second line of defence for
// log lines, annotations and env-shaped text.
var redactPatterns = []*regexp.Regexp{
	// Order matters: Bearer tokens first, so "Authorization: Bearer x"
	// does not leave x behind after the key:value rule eats "Bearer".
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._\-]+`),
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`),
	regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token|api[_-]?key|authorization)\s*[:=]\s*\S+`),
}

func Redact(s string) string {
	out := s
	for _, re := range redactPatterns {
		out = re.ReplaceAllStringFunc(out, func(m string) string {
			// Keep the key name visible, hide the value.
			for i, c := range m {
				if c == '=' || c == ':' {
					return m[:i+1] + " [REDACTED]"
				}
			}
			return "[REDACTED]"
		})
	}
	return out
}

func RedactLines(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = Redact(l)
	}
	return out
}
