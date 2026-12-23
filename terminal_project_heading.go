package rodlog

import (
	"strings"

	"github.com/mattn/go-runewidth"
)

func renderProjectHeading(
	label string,
	color string,
	width int,
) string {
	if width < 12 || width > 1000 {
		return label
	}

	available := width - 4

	title := runewidth.Truncate(
		" "+label+" ",
		available,
		"\u2026",
	)

	padding := max(
		0,
		available-runewidth.StringWidth(title),
	)

	return "\x1b[0;38;2;" + color + "m\uE0B6" +
		"\x1b[1;38;2;255;255;255;48;2;" +
		color + "m" +
		title +
		strings.Repeat(" ", padding) +
		"\x1b[0;38;2;" + color + "m\uE0B4" +
		"\x1b[0m"
}
