package components

import "github.com/charmbracelet/lipgloss"

// Card provides a lightweight bordered container.
func Card(content string, theme Theme, width int) string {
	if width < 8 {
		return content
	}

	return theme.Border.
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border.GetForeground()).
		Padding(0, 1).
		Width(width - 2).
		Render(content)
}
