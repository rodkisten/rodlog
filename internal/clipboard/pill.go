package clipboard

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

type PillState uint8

const (
	PillWaiting PillState = iota
	PillSuccess
	PillCancelled
	PillError
)

type StatusPill struct {
	CanCopyAll bool

	Preview string

	Theme   Theme
	State   PillState
	Width   int
	Spinner string
	Size    int
}

func blendColor(
	foreground string,
	background string,
	opacity float64,
) string {
	parse := func(value string) uint64 {
		result, _ := strconv.ParseUint(
			strings.TrimPrefix(value, "#"),
			16,
			32,
		)
		return result
	}

	fg := parse(foreground)
	bg := parse(background)

	channel := func(shift uint) uint64 {
		a := float64((fg >> shift) & 255)
		b := float64((bg >> shift) & 255)

		return uint64(
			a*opacity + b*(1-opacity) + 0.5,
		)
	}

	return fmt.Sprintf(
		"#%02X%02X%02X",
		channel(16),
		channel(8),
		channel(0),
	)
}

func (p StatusPill) palette() (
	foreground string,
	background string,
) {
	switch p.State {
	case PillSuccess:
		return "#86EFAC", "#203C30"

	case PillCancelled:
		return "#A1A1AA", "#303037"

	case PillError:
		return "#FCA5A5", "#48282E"

	default:
		return blendColor(
				p.Theme.Primary,
				"#FFFFFF",
				0.65,
			),
			blendColor(
				p.Theme.Primary,
				"#191824",
				0.25,
			)
	}
}

func (p StatusPill) content() (
	label string,
	detail string,
) {
	switch p.State {
	case PillSuccess:
		return "\u2713 Copied \u00B7 " +
				formatSize(p.Size),
			"Payload sent successfully"

	case PillCancelled:
		return "\u00D7 Cancelled",
			"Clipboard unchanged"

	case PillError:
		return "! Copy failed",
			"Unable to send payload"

	default:
		frame := ansi.Strip(p.Spinner)

		if frame == "" {
			frame = "\u2219\u2219\u2219"
		}

		return frame + " Clipboard \u00B7 " +
				formatSize(p.Size),
			"Enter to copy \u00B7 Any other key cancels"
	}
}

func (p StatusPill) Render() string {
	width := p.Width

	if width <= 0 {
		width = 58
	}

	if width > 1000 {
		width = 1000
	}

	fg, bg := p.palette()
	label, detail := p.content()

	if p.State == PillSuccess {
		detail = p.Preview
	}

	if width < 8 {
		return ansi.Truncate(label, width, "")
	}

	label = ansi.Truncate(
		label,
		width-4,
		"\u2026",
	)

	capStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(bg))

	bodyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(fg)).
		Background(lipgloss.Color(bg)).
		Bold(true)

	pill := capStyle.Render("\uE0B6") +
		bodyStyle.Render(" "+label+" ") +
		capStyle.Render("\uE0B4")

	available := width - ansi.StringWidth(pill)

	if available < 0 {
		available = 0
	}

	left := available / 2
	right := available - left

	dots := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#555563"))

	line := dots.Render(
		strings.Repeat("\u00B7", left),
	) +
		pill +
		dots.Render(
			strings.Repeat("\u00B7", right),
		)

	if p.State == PillWaiting && p.CanCopyAll {
		return line + "\n" + renderCopyChoiceHint(width)
	}

	detail = ansi.Truncate(
		detail,
		width,
		"\u2026",
	)

	padding := (width - ansi.StringWidth(detail)) / 2

	subtitle := strings.Repeat(
		" ",
		padding,
	) +
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#85858F")).
			Faint(true).
			Render(detail)

	if detail == "" {
		return line
	}

	return line + "\n" + subtitle
}
