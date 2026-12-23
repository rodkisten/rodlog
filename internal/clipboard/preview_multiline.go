package clipboard

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const DefaultPreviewLines = 5
const MaxPreviewLines = 50

func PreviewLines() int {
	value, err := strconv.Atoi(
		os.Getenv("RODLOG_CLIPBOARD_PREVIEW_LINES"),
	)

	if err != nil ||
		value < 0 ||
		value > MaxPreviewLines {
		return DefaultPreviewLines
	}

	return value
}

func MultilinePreview(
	data []byte,
	columns int,
	lines int,
) string {
	if columns <= 0 || lines <= 0 {
		return ""
	}

	columns = min(columns, MaxPreviewLimit)
	lines = min(lines, MaxPreviewLines)

	text := strings.ToValidUTF8(
		ansi.Strip(string(data)),
		"",
	)

	text = strings.ReplaceAll(text, "\r\n", "\n")

	text = strings.Map(func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		case unicode.Is(unicode.Cf, r):
			return -1
		case unicode.IsSpace(r):
			return ' '
		default:
			return r
		}
	}, text)

	text = strings.TrimSuffix(text, "\n")

	if text == "" {
		return ""
	}

	rows := strings.SplitN(text, "\n", lines+1)
	overflow := len(rows) > lines

	if overflow {
		rows = rows[:lines]
	}

	for i, row := range rows {
		row = strings.TrimRight(row, " ")

		if overflow && i == len(rows)-1 {
			if columns == 1 {
				row = "\u2026"
			} else {
				row = ansi.Truncate(
					row,
					columns-1,
					"",
				) + "\u2026"
			}
		}

		rows[i] = ansi.Truncate(
			row,
			columns,
			"\u2026",
		)
	}

	return strings.Join(rows, "\n")
}

func RenderPreview(
	data []byte,
	width int,
	limit int,
	lines int,
) string {
	if width <= 0 {
		width = 58
	}

	width = min(width, 1000)

	preview := BuildPreview(
		data,
		max(1, width-1),
		lines,
		limit,
	)

	if preview.Total == 0 {
		return ""
	}

	dots := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#555563")).
		Render(strings.Repeat("\u00B7", width-1))

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#85858F")).
		Faint(true)

	rows := strings.Split(preview.Text, "\n")

	for i, row := range rows {
		rows[i] = style.Render(row)
	}

	if preview.Remaining > 0 {
		footer := fmt.Sprintf(
			"(mais %d caracteres restantes)",
			preview.Remaining,
		)

		footer = ansi.Truncate(
			footer,
			max(1, width-1),
			"\u2026",
		)

		rows = append(
			rows,
			style.Render(footer),
		)
	}

	return "\n" + dots + "\n\n" +
		strings.Join(rows, "\n") + "\n\n"
}
