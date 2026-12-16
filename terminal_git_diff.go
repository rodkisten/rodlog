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
	case strings.HasPrefix(clean, " ") && opts.Color && opts.ViewportWidth > 0:
		guide, source := ui.AdaptiveIndentGuides(clean[1:], opts.ViewportWidth)
		return " " + diffIndentGuide(guide) + source + line[len(clean):], true
	case strings.HasPrefix(clean, "index "), strings.HasPrefix(clean, "new file mode "), strings.HasPrefix(clean, "deleted file mode "), strings.HasPrefix(clean, "old mode "), strings.HasPrefix(clean, "new mode "), strings.HasPrefix(clean, "similarity index "), strings.HasPrefix(clean, "rename from "), strings.HasPrefix(clean, "rename to "), strings.HasPrefix(clean, " "), strings.HasPrefix(clean, "\\ No newline"):
		return line, true
	default:
		s.inGitDiff = false
		return line, false
	}
	t := prismTerminal(opts.SemanticColors, opts.Color)
	removed := opts.Color && strings.HasPrefix(clean, "-") && !strings.HasPrefix(clean, "--- ")
	finish := func(body string) string {
		if removed { body = faintDiffSyntax(body) }
		return body + line[len(clean):]
	}
	if opts.Color && s.gitDiffFile != "" && len(clean) > 1 &&
		(clean[0] == '+' || clean[0] == '-') &&
		!strings.HasPrefix(clean, "+++ ") && !strings.HasPrefix(clean, "--- ") {
		if lexer := lexers.Match(s.gitDiffFile); lexer != nil {
			guide, source := ui.AdaptiveIndentGuides(clean[1:], opts.ViewportWidth)
			body, err := SyntaxHighlightWithTheme(source, lexer.Config().Name, opts.SyntaxTheme)
			if err == nil && ansi.Strip(body) == source && body != source {
				prefix := t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: clean[:1], Role: spans[0].Role}))
				return finish(wrapDiffCode(prefix, guide, body, opts.ViewportWidth, line[len(clean):])), true
			}
		}
	}
	return finish(t.Render(ui.Line(ui.Result, ui.Text, spans...))), true
}
