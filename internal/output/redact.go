package output

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Redact filters untrusted text before it reaches a terminal or a log.
func Redact(s string) string {
	// Check for required characters before running each pattern.
	// ReplaceAllString copies the entire input even when nothing matches.
	replace := func(possible bool, pattern *regexp.Regexp, replacement string) {
		if possible && pattern.MatchString(s) {
			s = pattern.ReplaceAllString(s, replacement)
		}
	}
	replace(strings.Contains(s, "-----BEGIN "), privateKey, mask)
	replace(strings.Contains(s, "ssh-") || strings.Contains(s, "ecdsa-") || strings.Contains(s, "sk-"), publicKey, mask)
	replace(strings.Contains(s, "://") && strings.Contains(s, "@"), userinfo, "${1}"+mask+"@")
	assignmentPossible := strings.ContainsAny(s, ":=") || strings.Contains(s, "--")
	if assignmentPossible || strings.ContainsAny(s, "Bb") && strings.ContainsAny(s, " \t") {
		// Include the long s in the regexp's Unicode case fold. ToLower already maps K to k.
		lower := strings.ReplaceAll(strings.ToLower(s), "ſ", "s")
		replace(strings.Contains(lower, "authorization:") || strings.Contains(lower, "cookie:"), header, "${1}: "+mask)
		replace(strings.Contains(lower, "bearer") || strings.Contains(lower, "basic"), authorization, "${1} "+mask)
		replace(assignmentPossible && hasCredential(lower), assignment, "${1}"+mask)
	}
	replace(strings.Contains(s, "_") || strings.Contains(s, "sk-"), knownToken, mask)
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// Each alternative in credentialName must contain at least one of these fragments.
func hasCredential(lower string) bool {
	return strings.Contains(lower, "pass") || strings.Contains(lower, "token") || strings.Contains(lower, "secret") ||
		strings.Contains(lower, "key") || strings.Contains(lower, "credential") ||
		strings.Contains(lower, "authorization") || strings.Contains(lower, "cookie")
}

// QuoteCommand quotes argv, masks values after sensitive options, and filters the line.
func QuoteCommand(argv []string) string {
	line := fmt.Sprintf("%q", argv)
	line = quotedOption.ReplaceAllString(line, `${1}"`+mask+`"`)
	return Redact(line)
}

const mask = "[redacted]"
const credentialName = `(?:password|passwd|passphrase|token|secret|api[_-]?key|private[_-]?key|access[_-]?key(?:[_-]?id)?|credential|authorization|cookie)`
const sensitive = `(?i)(?:[\w.-]*?` + credentialName + `s?)`

var (
	quotedOption  = regexp.MustCompile(`("--?` + sensitive + `" )"(?:\\.|[^"\\])*"`)
	privateKey    = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 -]*PRIVATE KEY-----.*?(?:-----END [A-Z0-9 -]*PRIVATE KEY-----|$)`)
	publicKey     = regexp.MustCompile(`\b(?:ssh-|ecdsa-|sk-)[\w@.-]+[ \t]+[A-Za-z0-9+/=]+[^\r\n]*`)
	userinfo      = regexp.MustCompile(`(?i)(\b[a-z][a-z0-9+.-]*://)[^\s/?#]+@`)
	authorization = regexp.MustCompile(`(?i)\b(Bearer|Basic)[ \t]+[^\s,;]+`)
	header        = regexp.MustCompile(`(?im)\b((?:proxy-)?authorization|(?:set-)?cookie):[ \t]*[^\r\n]*`)
	assignment    = regexp.MustCompile(`(\b` + sensitive + `\b["']?\s*[:=]\s*|--` + sensitive + `\s+)(?:"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s,;&]+)`)
	knownToken    = regexp.MustCompile(`\b(?:gh[pousr]_[\w]{12,}|github_pat_[\w]+|sk-[A-Za-z0-9_-]{16,})`)
)
