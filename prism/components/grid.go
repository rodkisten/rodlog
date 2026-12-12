package components

import "github.com/charmbracelet/lipgloss"

// MetricGrid adapts the number of columns to the available width.
func MetricGrid(metrics []Metric, theme Theme, width int) string {
	if len(metrics) == 0 {
		return ""
	}

	columns := 1

	switch {
	case width >= 100:
		columns = 4
	case width >= 64:
		columns = 3
	case width >= 32:
		columns = 2
	}

	gap := 2
	cellWidth := (width - gap*(columns-1)) / columns

	if cellWidth < 1 {
		cellWidth = 1
	}

	var rows []string

	for i := 0; i < len(metrics); i += columns {
		var cells []string

		for j := i; j < i+columns && j < len(metrics); j++ {
			cell := lipgloss.NewStyle().
				Width(cellWidth).
				Render(metrics[j].Render(theme))

			if len(cells) > 0 {
				cells = append(cells, "  ")
			}

			cells = append(cells, cell)
		}

		rows = append(rows,
			lipgloss.JoinHorizontal(lipgloss.Top, cells...),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}
