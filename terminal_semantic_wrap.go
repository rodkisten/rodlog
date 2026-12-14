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
		wrapped := ansi.Wordwrap(body, width, "")
		// Wordwrap may leave an oversized unbroken token. Hardwrap only
		// when needed, and retain the original whitespace in that case.
		if !terminalFitsViewport(wrapped, width) {
			wrapped = ansi.Hardwrap(body, width, true)
		}
		if end == "\r\n" {
			wrapped = strings.ReplaceAll(wrapped, "\n", "\r\n")
		}
		out.WriteString(wrapped)
		out.WriteString(end)
	}
	return out.String()
}
