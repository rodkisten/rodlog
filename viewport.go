package rodlog

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// AvailableColumns reserves visible cells for prefixes, borders and padding.
func AvailableColumns(width int, reserved ...int) int {
	if width <= 0 {
		return 0
	}
	for _, cells := range reserved {
		if cells > 0 {
			width -= cells
		}
	}
	return max(1, width)
}

// wrapViewport preserves ANSI sequences and wraps by terminal cells.
func wrapViewport(text string, width int) string {
	if width <= 0 || strings.ContainsRune(text, '\r') {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if ansi.StringWidth(line) <= width {
			continue
		}
		plain := ansi.Strip(line)
		// Source gutters and caret lines must retain their original alignment.
		if strings.Contains(plain, " │ ") || strings.Contains(plain, " | ") {
			continue
		}
		indent := len(plain) - len(strings.TrimLeft(plain, " "))
		indent = min(indent, width/4)
		if indent == 0 {
			lines[i] = ansi.Wrap(line, width, "")
			continue
		}
		wrapped := ansi.Wrap(line, width-indent, "")
		lines[i] = strings.ReplaceAll(wrapped, "\n", "\n"+strings.Repeat(" ", indent))
	}
	return strings.Join(lines, "\n")
}
