package rodlog

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func TestContextualResultContinuous(t *testing.T) {
	for _, width := range []int{40, 58, 80, 120} {
		for _, workspace := range []string{"", "VINYL"} {
			got := renderContextualResult(
				"ORB",
				workspace,
				"BUILD",
				"128;90;213",
				"71;54;116",
				30*time.Nanosecond,
				7,
				true,
				width,
			)

			plain := strings.TrimRight(
				ansi.Strip(got),
				"\r\n",
			)

			if runewidth.StringWidth(plain) != width {
				t.Fatalf(
					"width=%d got=%q",
					width,
					plain,
				)
			}

			if strings.Count(plain, "\uE0B6") != 1 {
				t.Fatal("multiple opening caps", plain)
			}

			if strings.Count(plain, "\uE0B4") != 1 {
				t.Fatal("multiple closing caps", plain)
			}

			for _, expected := range []string{
				"ORB",
				"0.00003ms",
				"\u2715 7",
			} {
				if !strings.Contains(plain, expected) {
					t.Fatal("missing", expected, plain)
				}
			}

			if !strings.Contains(
				got,
				"48;2;53;56;62",
			) {
				t.Fatal("missing graphite body")
			}

			if width >= 58 && workspace != "" {
				if !strings.Contains(plain, workspace) {
					t.Fatal("missing workspace", plain)
				}
			}
		}
	}
}

func TestContextualResultStatus(t *testing.T) {
	for _, tc := range []struct {
		code     int
		known    bool
		expected string
		color    string
	}{
		{0, true, "\u2713 0", "166;218;149"},
		{7, true, "\u2715 7", "237;135;150"},
		{0, false, "\u2014", "98;102;110"},
	} {
		got := renderContextualResult(
			"RODLOG",
			"",
			"TEST",
			"100;116;139",
			"59;65;82",
			time.Millisecond,
			tc.code,
			tc.known,
			58,
		)

		if !strings.Contains(
			ansi.Strip(got),
			tc.expected,
		) {
			t.Fatal("incorrect status", got)
		}

		if !strings.Contains(
			got,
			"48;2;"+tc.color,
		) {
			t.Fatal("incorrect status color", got)
		}
	}
}
