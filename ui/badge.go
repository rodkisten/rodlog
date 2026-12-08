package ui

// BadgeStyle decorates a normalized semantic foreground using bold reverse video.
// It does not change the underlying text or add padding to literal log streams.
func BadgeStyle(foreground string) string {
 if foreground == "" || foreground == "2" {
  foreground = "37"
 }
 return foreground + ";1;7"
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
