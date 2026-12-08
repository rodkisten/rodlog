package rodlog

import (
 "regexp"
 "strings"
)

var severityPrefix = regexp.MustCompile(`^\s*(INFO|NOTICE|WARN|WARNING|ERROR|FATAL|SUCCESS|DEBUG|TRACE)\b`)

// Reverse video uses the configured semantic foreground as the badge background,
// and the terminal background as its text color.
func severityBadgeStyle(label string, palette SemanticColors) string {
 var style string
 switch label {
 case "WARN","WARNING": style = semanticColor(palette.Warning,"33")
 case "ERROR","FATAL": style = semanticColor(palette.Error,"31")
 case "SUCCESS": style = semanticColor(palette.Success,"32")
 case "DEBUG","TRACE": style = semanticColor(palette.Muted,"37")
 default: style = semanticColor(palette.Info,"36")
 }
 if style == "2" { style = "37" }
 return strings.Join([]string{style,"1","7"},";")
}
