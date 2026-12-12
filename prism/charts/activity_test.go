package charts

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestActivityBounds(t *testing.T) {
	values := []int{0, 2, 8, 3, 15, 2, 1, 7, 3, 2, 0, 1}

	for _, width := range []int{1, 8, 24, 40, 58, 80} {
		output := Activity(values, width, 4)

		if strings.TrimSpace(output) == "" {
			t.Fatal("empty chart")
		}

		for _, line := range strings.Split(output, "\n") {
			if ansi.StringWidth(line) > width {
				t.Fatalf("chart exceeds width %d: %q", width, line)
			}
		}
	}
}

func TestActivityEmpty(t *testing.T) {
	if Activity(nil, 40, 4) != "No observations" {
		t.Fatal("missing empty state")
	}
}

func TestActivityZero(t *testing.T) {
	if Activity([]int{0, 0, 0}, 40, 4) != "···" {
		t.Fatal("unexpected zero activity")
	}
}

func TestPeak(t *testing.T) {
	if Peak([]int{0, 12, 4, 7}) != 12 {
		t.Fatal("incorrect peak")
	}
}
