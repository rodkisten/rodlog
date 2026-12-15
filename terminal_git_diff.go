package rodlog

import (
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

// Only color patch records after a recognized Git diff header.
func (s *TerminalStream) terminalGitDiff(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	var spans []ui.Span
	switch {
	case strings.HasPrefix(clean, "diff --git "):
		s.inGitDiff = true
		spans = append([]ui.Span{{Text: "diff --git ", Role: ui.Muted}}, ui.TokenizeText(strings.TrimPrefix(clean, "diff --git "))...)
	case !s.inGitDiff:
		return line, false
	case strings.HasPrefix(clean, "--- "), strings.HasPrefix(clean, "+++ "):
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
	return t.Render(ui.Line(ui.Result, ui.Text, spans...)) + line[len(clean):], true
}
