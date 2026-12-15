package ui

import (
	"image/color"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/mattn/go-runewidth"
)

// ActivityPill renders one transient row without moving the cursor.
func ActivityPill(width int, elapsed time.Duration, label string, foreground, background color.Color) string {
	if width < 12 {
		return ""
	}
	if label == "" {
		label = "Executando"
	}
	if strings.ContainsAny(label, "\r\n\t\x1b") {
		return ""
	}
	label = runewidth.Truncate(label, width-1-runewidth.StringWidth(" ● ● ●  "), "…")
	phase := int((elapsed / (160 * time.Millisecond)) % 3)
	if phase < 0 {
		phase = 0
	}
	base := lipgloss.NewStyle().Foreground(foreground).Background(background)
	capStyle := lipgloss.NewStyle().Foreground(background)
	dots := ""
	for i := 0; i < 3; i++ {
		dots += base.Faint(i != phase).Render("●")
		if i < 2 {
			dots += base.Render(" ")
		}
	}
	body := capStyle.Render("") + base.Render(" ") + dots + base.Render(" "+label+" ") + capStyle.Render("")
	cells := runewidth.StringWidth(" ● ● ● "+label+" ")
	if cells >= width {
		return ""
	}
	return strings.Repeat(" ", (width-cells)/2) + body
}
