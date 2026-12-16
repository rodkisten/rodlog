package rodlog

import (
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"

	"github.com/rodkisten/rodlog/ui"
)

// Only color patch records after a recognized Git diff header.
func (s *TerminalStream) terminalGitDiff(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	var spans []ui.Span
	switch {
	case strings.HasPrefix(clean, "diff --git "):
		s.inGitDiff = true
		s.gitDiffFile = ""
		spans = append([]ui.Span{{Text: "diff --git ", Role: ui.Muted}}, ui.TokenizeText(strings.TrimPrefix(clean, "diff --git "))...)
	case !s.inGitDiff:
		return line, false
	case strings.HasPrefix(clean, "--- "), strings.HasPrefix(clean, "+++ "):
		if strings.HasPrefix(clean, "+++ b/") {
			s.gitDiffFile = strings.TrimPrefix(clean, "+++ b/")
		}
		spans = []ui.Span{{Text: clean[:4], Role: ui.Muted}, {Text: clean[4:], Role: ui.File}}
	case strings.HasPrefix(clean, "@@ "):
		spans = []ui.Span{{Text: clean, Role: ui.Accent}}
	case strings.HasPrefix(clean, "+"):
		spans = []ui.Span{{Text: clean, Role: ui.Success}}
	case strings.HasPrefix(clean, "-"):
		spans = []ui.Span{{Text: clean, Role: ui.Error}}
	case strings.HasPrefix(clean, "index "), strings.HasPrefix(clean, " "), strings.HasPrefix(clean, "\\ No newline"):
		return line, true
	default:
		s.inGitDiff = false
		return line, false
	}
	t := prismTerminal(opts.SemanticColors, opts.Color)
	if opts.Color && strings.HasPrefix(clean, "-") && !strings.HasPrefix(clean, "--- ") {
		// Use one semantic deletion color and faint intensity for the entire row.
		body := t.Render(ui.Line(ui.Result, ui.Text, spans...))
		return "\x1b[2m" + strings.ReplaceAll(body, "\x1b[0m", "\x1b[0m\x1b[2m") + "\x1b[0m" + line[len(clean):], true
	}
	if opts.Color && s.gitDiffFile != "" && len(clean) > 1 &&
		(clean[0] == '+' || clean[0] == '-') &&
		!strings.HasPrefix(clean, "+++ ") && !strings.HasPrefix(clean, "--- ") {
		if lexer := lexers.Match(s.gitDiffFile); lexer != nil {
			body, err := SyntaxHighlightWithTheme(clean[1:], lexer.Config().Name, opts.SyntaxTheme)
			if err == nil && ansi.Strip(body) == clean[1:] && body != clean[1:] {
				prefix := t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: clean[:1], Role: spans[0].Role}))
				return prefix + body + line[len(clean):], true
			}
		}
	}
	return t.Render(ui.Line(ui.Result, ui.Text, spans...)) + line[len(clean):], true
}
