package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func TestContextualBadgeWidth(t *testing.T) {
	for _, width := range []int{24, 40, 58, 80, 120} {
		output := renderContextualBadge(
			"ORB",
			"VINYL",
			"TYPECHECK",
			"128;90;213",
			"71;54;116",
			width,
		)

		plain := ansi.Strip(output)

		if runewidth.StringWidth(plain) != width {
			t.Fatalf(
				"width=%d actual=%d output=%q",
				width,
				runewidth.StringWidth(plain),
				plain,
			)
		}

		if !strings.Contains(plain, "ORB") {
			t.Fatal(plain)
		}

		if !strings.Contains(output, "48;2;53;56;62") {
			t.Fatal("missing graphite body")
		}
	}
}

func TestContextualBadgeProjectColor(t *testing.T) {
	output := renderContextualBadge(
		"RODLOG",
		"",
		"PREFLIGHT",
		"100;116;139",
		"59;65;77",
		58,
	)

	plain := ansi.Strip(output)

	if !strings.Contains(plain, "RODLOG") ||
		strings.Contains(plain, "STEP") {
		t.Fatal(plain)
	}

	if !strings.Contains(output, "48;2;100;116;139") {
		t.Fatal("missing project background")
	}
}

func TestContextualBadgeWorkspace(t *testing.T) {
	output := renderContextualBadge(
		"ORB",
		"VINYL",
		"BUILD",
		"128;90;213",
		"71;54;116",
		58,
	)

	for _, expected := range []string{
		"ORB",
		"VINYL",
		"BUILD",
		"48;2;128;90;213",
		"48;2;71;54;116",
		"48;2;53;56;62",
	} {
		if !strings.Contains(output, expected) {
			t.Fatal("missing", expected)
		}
	}
}
