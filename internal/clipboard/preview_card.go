package clipboard

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type PreviewCard struct {
	Width    int
	Title    string
	Budget   PreviewBudget
	Metadata []string
}

func (c PreviewCard) Render() string {
	width := c.Width

	if width <= 0 {
		width = 58
	}

	width = min(width, 1000)

	if c.Budget.Total == 0 {
		return ""
	}

	// Leave one terminal cell unused to avoid
	// automatic wrapping on narrow terminals.
	outer := max(1, width-1)

	padding := 1
	bordered := outer >= 12

	if outer < 24 {
		padding = 0
	}

	if !bordered {
		padding = 0
	}

	inner := outer - padding*2

	if bordered {
		inner -= 2
	}

	inner = max(1, inner)

	title := c.Title

	if title == "" {
		title = "Output preview"
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(ResolveTheme().Accent()).
		Bold(true)

	bodyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#92929F")).
		Faint(true)

	metaStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#777783"))

	separatorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#484850"))

	fit := func(value string) string {
		return ansi.Truncate(
			value,
			inner,
			"\u2026",
		)
	}

	separator := separatorStyle.Render(
		strings.Repeat("\u00B7", inner),
	)

	rows := []string{
		titleStyle.Render(fit(title)),
		separator,
	}

	visible := strings.TrimLeft(
		c.Budget.Text,
		"\n",
	)

	for _, line := range strings.Split(
		visible,
		"\n",
	) {
		rows = append(
			rows,
			bodyStyle.Render(fit(line)),
		)
	}

	if c.Budget.Remaining > 0 {
		footer := fmt.Sprintf(
			"(mais %d caracteres restantes)",
			c.Budget.Remaining,
		)

		// Wrap metadata instead of hiding its count.
		for _, line := range strings.Split(
			ansi.Hardwrap(footer, inner, false),
			"\n",
		) {
			rows = append(
				rows,
				metaStyle.Render(line),
			)
		}
	}

	if len(c.Metadata) > 0 {
		rows = append(rows, separator)

		for _, item := range c.Metadata {
			for _, line := range strings.Split(
				ansi.Hardwrap(item, inner, false),
				"\n",
			) {
				rows = append(
					rows,
					metaStyle.Render(line),
				)
			}
		}
	}

	content := strings.Join(rows, "\n")

	borderWidth := 0

	if bordered {
		borderWidth = 2
	}

	// Lip Gloss v2 Width includes padding and borders.
	// The content budget excludes both.
	style := lipgloss.NewStyle().
		Width(inner+padding*2+borderWidth).
		Background(lipgloss.Color("#1C1C23")).
		Padding(0, padding)

	if bordered {
		style = style.
			Border(lipgloss.RoundedBorder()).
			BorderForeground(
				lipgloss.Color("#484850"),
			).
			BorderBackground(
				lipgloss.Color("#1C1C23"),
			)
	}

	return "\n" + style.Render(content) + "\n\n"
}

func previewCardContentWidth(width int) int {
	if width <= 0 {
		width = 58
	}

	width = min(width, 1000)

	outer := max(1, width-1)

	switch {
	case outer >= 24:
		return outer - 4
	case outer >= 12:
		return outer - 2
	default:
		return outer
	}
}
