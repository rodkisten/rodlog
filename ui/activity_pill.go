package ui

import (
	"image/color"
 "fmt"
 "math"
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
	fr,fg,fb,_ := foreground.RGBA()
 br,bg,bb,_ := background.RGBA()
	base := lipgloss.NewStyle().Foreground(foreground).Background(background)
	capStyle := lipgloss.NewStyle().Foreground(background)
	dots := ""
	for i := 0; i < 3; i++ {
		phase := float64(elapsed)/float64(900*time.Millisecond)*2*math.Pi-float64(i)*2*math.Pi/3
		weight := 0.30+0.70*(1+math.Cos(phase))/2
		mix := func(a,b uint32) uint8 { return uint8((float64(a)*weight+float64(b)*(1-weight))/257) }
		dots += fmt.Sprintf("\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm●\x1b[0m",mix(fr,br),mix(fg,bg),mix(fb,bb),br/257,bg/257,bb/257)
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
