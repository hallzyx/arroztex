package main

import (
	"fmt"
	"path"
	"regexp"
	"strings"
	"unicode"
)

// Text kept for the agent is masked when it is read, so originals are never
// retained. Masking is pattern based: it prefers hiding too much, and it can
// still miss a secret. The person sees every result before it is sent.
const hiddenLine = "[línea oculta: posible secreto]"

var (
	secretName  = regexp.MustCompile(`(?i)(passw(or)?d|passwd|pwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|client[_-]?key|credential|authorization|cookie|connection[_-]?string|dsn)[a-z0-9_.-]*["'\]]?\s*(:=|=>|[:=])\s*\S`)
	secretShape = regexp.MustCompile(`(?i)\b(sk-|sk_live_|sk_test_|rk_live_|ghp_|gho_|ghu_|ghs_|github_pat_|glpat-|xox[abprs]-|vck_|npm_|hf_|AIza)[a-z0-9_-]{8,}|\b(AKIA|ASIA)[0-9A-Z]{16}\b|\beyJ[a-z0-9_-]{8,}\.[a-z0-9_-]{6,}|\bbearer\s+[a-z0-9._~+/=-]{8,}|[a-z][a-z0-9+.-]*://[^/\s:@"']+:[^/\s@"']+@`)
	opaqueWord  = regexp.MustCompile(`[A-Za-z0-9+/_=-]{32,}`)
	envValue    = regexp.MustCompile(`^(\s*(?:export\s+)?[A-Za-z_][A-Za-z0-9_.-]*\s*=)\s*\S.*$`)
)

// Running every pattern on every line is slow on large projects. A line can only
// match when it holds one of these fragments or a long word.
var secretHints = []string{"passw", "pwd", "secret", "token", "key", "credential", "authorization", "cookie", "connection", "dsn",
	"sk-", "sk_", "ghp_", "gho_", "ghu_", "ghs_", "github_pat_", "glpat-", "xox", "vck_", "npm_", "hf_", "aiza", "akia", "asia", "eyj", "bearer", "://"}

func suspicious(line string) bool {
	lower := strings.ToLower(line)
	for _, hint := range secretHints {
		if strings.Contains(lower, hint) {
			return true
		}
	}
	return false
}

func longWord(line string) bool {
	run := 0
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '+' || c == '/' || c == '_' || c == '=' || c == '-' {
			if run++; run >= 32 {
				return true
			}
		} else {
			run = 0
		}
	}
	return false
}

// mixed reports whether a long word looks generated instead of written.
func mixed(word string) bool {
	var upper, lower, digit bool
	for _, c := range word {
		upper = upper || unicode.IsUpper(c)
		lower = lower || unicode.IsLower(c)
		digit = digit || unicode.IsDigit(c)
	}
	return digit && (upper || lower) && (upper && lower || strings.Count(word, "/") == 0)
}

func hideSecrets(name, content string) string {
	env := strings.HasPrefix(strings.ToLower(path.Base(name)), ".env")
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	key := false
	for i, line := range lines {
		if strings.Contains(line, "-----BEGIN ") && strings.Contains(line, "PRIVATE KEY") {
			key = true
		}
		if key {
			if strings.Contains(line, "-----END ") {
				key = false
			}
			lines[i] = hiddenLine
			continue
		}
		hide := suspicious(line) && (secretName.MatchString(line) || secretShape.MatchString(line) || rules[0].pattern.MatchString(line) || rules[1].pattern.MatchString(line))
		if !hide && longWord(line) {
			for _, word := range opaqueWord.FindAllString(line, -1) {
				hide = hide || mixed(word)
			}
		}
		switch {
		case hide:
			lines[i] = hiddenLine
		case env && envValue.MatchString(line):
			lines[i] = envValue.ReplaceAllString(line, "${1}[oculto]")
		default:
			// Invisible marks are shown as code points so they cannot hide text.
			var b strings.Builder
			for _, c := range line {
				if c != '\t' && (unicode.IsControl(c) || unicode.Is(unicode.Cf, c)) {
					fmt.Fprintf(&b, "⟨U+%04X⟩", c)
				} else {
					b.WriteRune(c)
				}
			}
			lines[i] = b.String()
		}
	}
	return strings.Join(lines, "\n")
}
