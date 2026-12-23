package clipboard

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func formatCharacterCount(value int) string {
	raw := strconv.Itoa(value)

	if value < 1000 {
		return raw
	}

	var out strings.Builder

	for i, digit := range raw {
		if i > 0 && (len(raw)-i)%3 == 0 {
			out.WriteByte('.')
		}

		out.WriteRune(digit)
	}

	return out.String()
}

func layoutPreviewMetadata(
	items []string,
	width int,
) []string {
	if len(items) == 0 || width <= 0 {
		return nil
	}

	rows := make([]string, 0, len(items))

	if len(items) >= 2 {
		left := items[0]
		right := items[1]

		space := width -
			ansi.StringWidth(left) -
			ansi.StringWidth(right)

		if space >= 3 {
			rows = append(
				rows,
				left+strings.Repeat(" ", space)+right,
			)

			items = items[2:]
		}
	}

	for _, item := range items {
		rows = append(
			rows,
			strings.Split(
				ansi.Hardwrap(item, width, false),
				"\n",
			)...,
		)
	}

	return rows
}
