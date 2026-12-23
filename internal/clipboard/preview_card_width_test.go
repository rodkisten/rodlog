package clipboard

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPreviewCardExactWidth(t *testing.T) {
	data := []byte(
		"first line\n" +
			"second line\n" +
			"\u4F60\u597D \U0001F680\n" +
			"fourth line\n" +
			"fifth line\n" +
			strings.Repeat("x", 1000),
	)

	for _, width := range []int{
		8, 12, 13, 20, 24, 25,
		32, 36, 40, 58, 80, 120,
	} {
		got := RenderPreviewWithMetadata(
			data,
			width,
			80,
			5,
			[]string{
				"Copy: 50000 characters",
				"Omitted: 123456 characters",
			},
		)

		if got == "" {
			t.Fatalf(
				"empty card at width %d",
				width,
			)
		}

		for _, row := range strings.Split(
			got,
			"\n",
		) {
			if row == "" {
				continue
			}

			actual := ansi.StringWidth(row)
			expected := width - 1

			if actual != expected {
				t.Fatalf(
					"terminal=%d expected=%d actual=%d row=%q",
					width,
					expected,
					actual,
					ansi.Strip(row),
				)
			}
		}

		t.Logf(
			"PASS: terminal=%d card=%d",
			width,
			width-1,
		)
	}
}
