package clipboard

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCopyChoicePillRealNewline(t *testing.T) {
	for _, width := range []int{
		12, 20, 24, 36, 58, 80, 120,
	} {
		pill := StatusPill{
			Theme:      ResolveTheme(),
			State:      PillWaiting,
			Width:      width,
			Size:       80,
			CanCopyAll: true,
		}

		rendered := ansi.Strip(pill.Render())
		rows := strings.Split(rendered, "\n")

		if len(rows) < 2 {
			t.Fatalf(
				"width %d: missing shortcut row",
				width,
			)
		}

		if strings.Contains(rendered, `\n`) {
			t.Fatalf(
				"width %d: escaped newline leaked",
				width,
			)
		}

		for _, row := range rows {
			if ansi.StringWidth(row) > width {
				t.Fatalf(
					"width %d: overflow: %q",
					width,
					row,
				)
			}
		}

		if width >= 58 {
			hints := strings.Join(rows[1:], " ")

			for _, expected := range []string{
				"Enter",
				"Copy all",
				"Esc",
			} {
				if !strings.Contains(hints, expected) {
					t.Fatalf(
						"missing shortcut %q",
						expected,
					)
				}
			}
		}
	}
}
