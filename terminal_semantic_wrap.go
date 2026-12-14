package rodlog

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Wrap only printable semantic output with SGR styling. Preserve unknown
// controls and existing line endings; never apply this to the raw fallback.
func wrapTerminalSemantic(rendered string, width int) string {
	if width < 12 || width > 1000 || terminalFitsViewport(rendered, width) {
		return rendered
	}
	if _, ok := terminalCellWidths(rendered); !ok {
		return rendered
	}
	var out strings.Builder
	for _, row := range strings.SplitAfter(rendered, "\n") {
		body := strings.TrimSuffix(row, "\n")
		end := row[len(body):]
		if strings.HasSuffix(body, "\r") && end == "\n" {
			body = strings.TrimSuffix(body, "\r")
			end = "\r\n"
		}
		// Leave already fitting rows untouched. Reserve continuation space
		// only for rows that actually need wrapping.
		if terminalFitsViewport(body, width) {
			out.WriteString(body)
			out.WriteString(end)
			continue
		}
		plain := ansi.Strip(body)
		leading := len(plain) - len(strings.TrimLeft(plain, " "))
		indent := min(leading+2, width/4)
		budget := width - indent
		wrapped := ansi.Wordwrap(body, budget, "")
		// Wordwrap may leave an oversized unbroken token. Hardwrap only
		// when needed, and retain the original whitespace in that case.
		if !terminalFitsViewport(wrapped, budget) {
			wrapped = ansi.Hardwrap(body, budget, true)
		}
		wrapped = strings.ReplaceAll(wrapped, "\n", "\n"+strings.Repeat(" ", indent))
		if end == "\r\n" {
			wrapped = strings.ReplaceAll(wrapped, "\n", "\r\n")
		}
		out.WriteString(wrapped)
		out.WriteString(end)
	}
	return out.String()
}
