package clipboard

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func renderCopyChoiceHint(width int) string {
	if width <= 0 {
		return ""
	}

	keyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#B3B3BF")).
		Background(lipgloss.Color("#303039")).
		Bold(true)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#92929F"))

	key := func(value, label string) string {
		return keyStyle.Render(" "+value+" ") +
			labelStyle.Render(" "+label)
	}

	items := []string{
		key("Enter", "Copy"),
		key("A", "Copy all"),
		key("Esc", "Cancel"),
	}

	var rows []string
	current := ""

	for _, item := range items {
		if ansi.StringWidth(item) > width {
			if current != "" {
				rows = append(rows, current)
				current = ""
			}

			rows = append(
				rows,
				strings.Split(
					ansi.Hardwrap(item, width, false),
					"\n",
				)...,
			)

			continue
		}

		candidate := item

		if current != "" {
			candidate = current + "  " + item
		}

		if ansi.StringWidth(candidate) > width {
			rows = append(rows, current)
			current = item
		} else {
			current = candidate
		}
	}

	if current != "" {
		rows = append(rows, current)
	}

	for i, row := range rows {
		padding := max(
			0,
			(width-ansi.StringWidth(row))/2,
		)

		rows[i] = strings.Repeat(" ", padding) + row
	}

	return strings.Join(rows, "\n")
}
