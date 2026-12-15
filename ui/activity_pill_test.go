package ui

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

func TestActivityPillResponsive(t *testing.T) {
	fg := color.RGBA{187, 154, 247, 255}
	bg := color.RGBA{36, 45, 67, 255}
	for _, width := range []int{12, 40, 58, 80, 120} {
		row := ActivityPill(width, 0, "Executando", fg, bg)
		if row == "" {
			t.Fatalf("empty pill at width %d", width)
		}
		plain := ansi.Strip(row)
		if runewidth.StringWidth(plain) >= width || strings.ContainsAny(plain, "\r\n") {
			t.Fatalf("unsafe row at width %d: %q", width, plain)
		}
	}
	if ActivityPill(58, 0, "Executando", fg, bg) == ActivityPill(58, 160*time.Millisecond, "Executando", fg, bg) {
		t.Fatal("animation frames must differ")
	}
}
