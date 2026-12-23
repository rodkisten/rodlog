package clipboard

import (
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

const DefaultPreviewLimit = 80
const MaxPreviewLimit = 4096

func PreviewLimit() int {
	raw := os.Getenv(
		"RODLOG_CLIPBOARD_PREVIEW_LIMIT",
	)

	value, err := strconv.Atoi(raw)

	if err != nil ||
		value < 0 ||
		value > MaxPreviewLimit {
		return DefaultPreviewLimit
	}

	return value
}

func Preview(data []byte, limit int) string {
	if limit <= 0 {
		return ""
	}

	if limit > MaxPreviewLimit {
		limit = MaxPreviewLimit
	}

	text := strings.ToValidUTF8(
		ansi.Strip(string(data)),
		"",
	)

	text = strings.Map(
		func(r rune) rune {
			switch {
			case unicode.IsSpace(r):
				return ' '

			case unicode.IsControl(r):
				return -1

			case unicode.Is(unicode.Cf, r):
				return -1

			default:
				return r
			}
		},
		text,
	)

	text = strings.Join(
		strings.Fields(text),
		" ",
	)

	return ansi.Truncate(
		text,
		limit,
		"\u2026",
	)
}
