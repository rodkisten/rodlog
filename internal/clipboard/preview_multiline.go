package clipboard

import (
	"os"
	"strconv"
	"strings"
	"unicode"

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
	return RenderPreviewWithMetadata(
		data,
		width,
		limit,
		lines,
		nil,
	)
}

func RenderPreviewWithMetadata(
	data []byte,
	width int,
	limit int,
	lines int,
	metadata []string,
) string {
	preview := BuildPreview(
		data,
		previewCardContentWidth(width),
		lines,
		limit,
	)

	return PreviewCard{
		Width:    width,
		Title:    "Output preview",
		Budget:   preview,
		Metadata: metadata,
	}.Render()
}
