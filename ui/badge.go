package ui

import (
 "strings"
 "github.com/charmbracelet/x/ansi"
)

// BadgeStyle decorates a normalized semantic foreground using bold reverse video.
// It does not change the underlying text or add padding to literal log streams.
func BadgeStyle(foreground string) string {
 if foreground == "" || foreground == Dim {
  foreground = "37"
 }
 return Style(foreground, Bold, Reverse)
}

// Badge renders a standalone visual label with optional symmetric padding.
// Padding is presentation-only; callers retain the original semantic label.
func (t Terminal) Badge(label string, role Role, padding int) string {
 if padding < 0 { padding = 0 }
 if padding > 8 { padding = 8 }
 if !t.Color { return label }
 palette := Palette{role: BadgeStyle(t.Palette[role])}
 for i := 0; i < padding; i++ { label = " " + label + " " }
 return (Terminal{Color:true, Palette:palette}).Render(Line(Result,role,Span{Text:label}))
}

// StatusBadge aligns status labels to a shared minimum width of nine columns.
// Longer labels remain intact; plain output contains no decorative padding.
func (t Terminal) StatusBadge(label string, role Role) string {
 if !t.Color { return label }
 return t.Badge(label+strings.Repeat(" ",max(0,7-ansi.StringWidth(label))),role,1)
}
