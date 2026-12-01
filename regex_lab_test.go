package rodlog

import (
	"regexp"
	"strings"
	"testing"
)

// The same literal vocabulary and corpus are used for every strategy.
var regexLabPatterns = []string{
	"permission denied", "command not found", "no such file or directory",
	"connection refused", "invalid argument", "syntax error",
	"failed to solve", "cannot find module",
}

var regexLabCorpus = []string{
	"Progress: resolved 42, reused 40, downloaded 2, added 2",
	"ordinary output",
	"cat: /missing: No such file or directory",
	"bash: missing: command not found",
	"error: permission denied",
	"ERROR: failed to solve: invalid argument",
	"ação concluída",
	"server: connection refused",
	"Syntax error near unexpected token",
	"Error: Cannot find module 'example'",
}

func regexLabMatchers() map[string]func(string) bool {
	parts := make([]string, len(regexLabPatterns))
	compiled := make([]*regexp.Regexp, len(parts))
	for i, pattern := range regexLabPatterns {
		parts[i] = regexp.QuoteMeta(pattern)
		compiled[i] = regexp.MustCompile("(?i)" + parts[i])
	}
	union := regexp.MustCompile("(?i)(?:" + strings.Join(parts, "|") + ")")
	return map[string]func(string) bool{
		"regexp-separate": func(line string) bool {
			for _, re := range compiled {
				if re.MatchString(line) {
					return true
				}
			}
			return false
		},
		"regexp-union": union.MatchString,
		"native-contains": func(line string) bool {
			line = strings.ToLower(line)
			for _, pattern := range regexLabPatterns {
				if strings.Contains(line, pattern) {
					return true
				}
			}
			return false
		},
	}
}

func TestRegexLabCorpus(t *testing.T) {
	matchers := regexLabMatchers()
	for _, line := range regexLabCorpus {
		want := matchers["regexp-separate"](line)
		for name, match := range matchers {
			if got := match(line); got != want {
				t.Errorf("%s: %q: got %v, want %v", name, line, got, want)
			}
		}
	}
}

var regexLabSink bool

func BenchmarkRegexLab(b *testing.B) {
	for name, match := range regexLabMatchers() {
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				regexLabSink = match(regexLabCorpus[i%len(regexLabCorpus)])
			}
		})
	}
}
