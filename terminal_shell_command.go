package rodlog

import (
	"github.com/rodkisten/rodlog/ui"
	"regexp"
	"strings"
)

// Only explicit dollar-prefixed command records are recognized.
// Interactive prompt editing remains outside the stream safety gate.
var loggedShellCommand = regexp.MustCompile(`^\$ [A-Za-z0-9_./-]+(?:[ ]|$)`)
var loggedShellToken = regexp.MustCompile(`"[^"]*"|'[^']*'|&&|\|\||[|;]|[^ \t|;]+|[ \t]+`)

func shellCommandSpans(value string) []ui.Span {
	spans := []ui.Span{{Text: "$ ", Role: ui.Muted}}
	command := true
	for _, word := range loggedShellToken.FindAllString(value[2:], -1) {
		switch {
		case strings.TrimSpace(word) == "":
			spans = append(spans, ui.Span{Text: word, Role: ui.Text})
		case word == "&&" || word == "||" || word == "|" || word == ";":
			spans = append(spans, ui.Span{Text: word, Role: ui.Accent})
			command = true
		case command:
			spans = append(spans, ui.Span{Text: word, Role: ui.Primary})
			command = false
		case strings.HasPrefix(word, "-"):
			spans = append(spans, ui.Span{Text: word, Role: ui.Info})
		default:
			spans = append(spans, ui.TokenizeText(word)...)
		}
	}
	return spans
}

func terminalShellCommand(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	if !loggedShellCommand.MatchString(clean) {
		return line, false
	}
	if !opts.Color {
		return line, true
	}
	spans := shellCommandSpans(clean)
	var original strings.Builder
	for _, span := range spans {
		original.WriteString(span.Text)
	}
	if original.String() != clean {
		return line, false
	}
	return "\x1b[2m" + clean + "\x1b[0m" + line[len(clean):], true
}
