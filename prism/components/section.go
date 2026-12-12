package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Section creates a lightweight visual boundary.
func Section(title string, width int, theme Theme) string {
	label := theme.Accent.Bold(true).Render(title)
	remaining := width - lipgloss.Width(label) - 1

	if remaining <= 0 {
		return label
	}

	return label + " " +
		theme.Border.Render(strings.Repeat("─", remaining))
}
