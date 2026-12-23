package clipboard

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// PreviewBudget describes visible content independently
// of the original clipboard payload.
type PreviewBudget struct {
	Text      string
	Total     int
	Displayed int
	Remaining int
}

func normalizePreview(data []byte) string {
	text := strings.ToValidUTF8(
		ansi.Strip(string(data)),
		"",
	)

	text = strings.ReplaceAll(
		text,
		"\r\n",
		"\n",
	)

	return strings.Map(func(r rune) rune {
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
}

func takePreviewRunes(
	text string,
	limit int,
) string {
	if limit <= 0 {
		return ""
	}

	count := 0

	for offset := range text {
		if count == limit {
			return text[:offset]
		}

		count++
	}

	return text
}

// BuildPreview applies independent row, column and
// total character budgets. It never modifies data.
//
// Remaining counts normalized Unicode code points
// omitted from the visible preview.
func BuildPreview(
	data []byte,
	columns int,
	lines int,
	limit int,
) PreviewBudget {
	if columns <= 0 ||
		lines <= 0 ||
		limit <= 0 {
		return PreviewBudget{}
	}

	columns = min(columns, MaxPreviewLimit)
	lines = min(lines, MaxPreviewLines)
	limit = min(limit, MaxPreviewLimit)

	text := normalizePreview(data)

	result := PreviewBudget{
		Total: utf8.RuneCountInString(text),
	}

	if text == "" {
		return result
	}

	remaining := limit
	var out strings.Builder

	for row := 0; row < lines; row++ {
		if remaining <= 0 {
			break
		}

		line, rest, newline := strings.Cut(
			text,
			"\n",
		)

		line = takePreviewRunes(
			line,
			remaining,
		)

		line = ansi.Truncate(
			line,
			columns,
			"",
		)

		out.WriteString(line)

		count := utf8.RuneCountInString(line)
		remaining -= count

		if !newline ||
			row+1 >= lines ||
			remaining <= 0 {
			break
		}

		out.WriteByte('\n')
		remaining--

		text = rest
	}

	result.Text = out.String()

	result.Displayed = utf8.RuneCountInString(
		result.Text,
	)

	result.Remaining = max(
		0,
		result.Total-result.Displayed,
	)

	return result
}
