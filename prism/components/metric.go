package components

import "github.com/charmbracelet/lipgloss"

// Metric presents a primary value with secondary context.
type Metric struct {
	Label string
	Value string
	Unit  string
	Hint  string
}

func (m Metric) Render(theme Theme) string {
	value := theme.Text.Bold(true).Render(m.Value)

	if m.Unit != "" {
		value += theme.Muted.Render(" " + m.Unit)
	}

	lines := []string{
		theme.Muted.Render(m.Label),
		value,
	}

	if m.Hint != "" {
		lines = append(lines, theme.Accent.Render(m.Hint))
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
