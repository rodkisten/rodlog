package clipboard

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestStatusPillWidth(t *testing.T) {
	for _, width := range []int{
		8, 16, 24, 32, 40, 58, 80, 120,
	} {
		for _, state := range []PillState{
			PillWaiting,
			PillSuccess,
			PillCancelled,
			PillError,
		} {
			pill := StatusPill{
				Theme:   ResolveTheme(),
				State:   state,
				Width:   width,
				Size:    2418,
				Preview: "Sample preview",
			}

			lines := strings.Split(
				pill.Render(),
				"\n",
			)

			if len(lines) != 2 {
				t.Fatal("expected two lines")
			}

			if got := ansi.StringWidth(
				lines[0],
			); got != width {
				t.Fatalf(
					"width %d: got %d",
					width,
					got,
				)
			}

			if ansi.StringWidth(lines[1]) > width {
				t.Fatal("subtitle overflow")
			}
		}
	}
}

func TestStatusPillColors(t *testing.T) {
	theme := Theme{
		Primary: "#805AD5",
	}

	expected := map[PillState]string{
		PillWaiting:   "#332950",
		PillSuccess:   "#203C30",
		PillCancelled: "#303037",
		PillError:     "#48282E",
	}

	for state, want := range expected {
		pill := StatusPill{
			Theme: theme,
			State: state,
		}

		_, got := pill.palette()

		if got != want {
			t.Fatalf(
				"state %d: got %s want %s",
				state,
				got,
				want,
			)
		}
	}
}

func TestStatusPillCentered(t *testing.T) {
	rendered := ansi.Strip(StatusPill{
		Theme: ResolveTheme(),
		State: PillWaiting,
		Width: 58,
		Size:  2418,
	}.Render())

	line := strings.Split(rendered, "\n")[0]

	left := strings.Index(line, "\uE0B6")
	right := strings.Index(line, "\uE0B4")

	if left < 0 || right <= left {
		t.Fatal("missing rounded caps")
	}

	before := ansi.StringWidth(line[:left])

	after := ansi.StringWidth(
		line[right+len("\uE0B4"):],
	)

	difference := before - after

	if difference < -1 || difference > 1 {
		t.Fatal("pill is not centered")
	}
}
