package rodlog

import (
	"regexp"
	"strings"

	"github.com/rodkisten/rodlog/ui"
)

var gitStatLine = regexp.MustCompile(`^( +)(.+?)( +\| +)([0-9]+)( +)([+-]+)$`)
var gitStatSummary = regexp.MustCompile(`^ ?[0-9]+ files? changed(?:, [0-9]+ insertions?\(\+\))?(?:, [0-9]+ deletions?\(-\))?$`)

func terminalGitStat(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	ending := line[len(clean):]
	t := prismTerminal(opts.SemanticColors, opts.Color)
	render := func(value string, role ui.Role) string {
		return t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: value, Role: role}))
	}
	if m := gitStatLine.FindStringSubmatch(clean); m != nil {
		name := render(m[1], ui.Text)+render(m[2], ui.File)
		bar := render(m[4], ui.Number)+m[5]
		for _, ch := range m[6] {
			role := ui.Success
			if ch == '-' { role = ui.Error }
			bar += render(string(ch), role)
		}
		if !opts.Color { return line, true }
		if opts.ViewportWidth > 0 && !terminalFitsViewport(name+m[3]+bar, opts.ViewportWidth-1) {
			return wrapTerminalSemantic(terminalMetadataPair(name, bar, opts.ViewportWidth, ending)+ending, opts.ViewportWidth), true
		}
		return name+m[3]+bar+ending, true
	}
	if !gitStatSummary.MatchString(clean) { return line, false }
	parts := strings.Split(clean, ", ")
	for i, part := range parts {
		role := ui.Number
		if strings.Contains(part, "insertion") { role = ui.Success }
		if strings.Contains(part, "deletion") { role = ui.Error }
		parts[i] = render(part, role)
	}
	return wrapTerminalSemantic(strings.Join(parts, ", ")+ending, opts.ViewportWidth), true
}
