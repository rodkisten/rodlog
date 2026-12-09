package ui

import "strings"

// Text attributes are independent of foreground and background colors.
const (
 Bold = "1"
 Dim = "2"
 Italic = "3"
 Underline = "4"
 Reverse = "7"
)

// Style joins normalized SGR attributes and colors in declaration order.
func Style(parts ...string) string {
 values := make([]string, 0, len(parts))
 for _, part := range parts {
  if part != "" { values = append(values, part) }
 }
 return strings.Join(values, ";")
}
