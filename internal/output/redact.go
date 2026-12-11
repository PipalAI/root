package output

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Redact filters untrusted text before it reaches a terminal or a log.
func Redact(s string) string {
	s = privateKey.ReplaceAllString(s, mask)
	s = publicKey.ReplaceAllString(s, mask)
	s = userinfo.ReplaceAllString(s, "${1}"+mask+"@")
	s = header.ReplaceAllString(s, "${1}: "+mask)
	s = authorization.ReplaceAllString(s, "${1} "+mask)
	s = assignment.ReplaceAllString(s, "${1}"+mask)
	s = knownToken.ReplaceAllString(s, mask)
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, s)
}

// QuoteCommand quotes argv, masks values after sensitive options, and filters the line.
func QuoteCommand(argv []string) string {
	line := fmt.Sprintf("%q", argv)
	line = quotedOption.ReplaceAllString(line, `${1}"`+mask+`"`)
	return Redact(line)
}

const mask = "[redacted]"
const sensitive = `(?i)(?:[\w.-]*?(?:password|passwd|passphrase|token|secret|api[_-]?key|private[_-]?key|access[_-]?key(?:[_-]?id)?|credential|authorization|cookie)s?)`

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
