package ui

import "strings"

// Palette maps semantic roles to normalized SGR foreground styles.
type Palette map[Role]string

// Terminal renders visual nodes without changing their literal text.
type Terminal struct {
 Color bool
 Palette Palette
 DateLayout string
}

// Render preserves whitespace and renders children in declaration order.
func (t Terminal) Render(n Node) string {
 var out strings.Builder
 t.render(&out, n)
 return out.String()
}

func (t Terminal) render(out *strings.Builder, n Node) {
 if n.Layout != "" { out.WriteString(t.renderLayout(n)); return }
 for _, span := range n.Spans {
  role := span.Role
  if role == "" { role = n.Role }
  style := t.Palette[role]
  if !t.Color || style == "" || strings.TrimSpace(span.Text) == "" {
   out.WriteString(span.Text)
   continue
  }
  // Keep line endings outside the style so shell prompts remain clean.
  body := strings.TrimRight(span.Text, "\r\n")
  ending := span.Text[len(body):]
  body = formatSemanticDate(body, role, t.DateLayout)
  out.WriteString("\x1b["+style+"m"+body+"\x1b[0m")
  out.WriteString(ending)
 }
 for _, child := range n.Children { t.render(out, child) }
}
