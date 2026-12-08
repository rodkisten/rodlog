package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestSeverityBadgeLayout(t *testing.T) {
 for _, label := range []string{"INFO","WARNING","ERROR","SUCCESS"} {
  input := label+" Ready"
  got := layoutSeverityBadge(highlightLineWithColors(input,SemanticColors{}))
  plain := ansi.Strip(got)
  if len(plain)!=15 || plain[10:]!="Ready" { t.Errorf("layout: %q",plain) }
  if string(Render(Event{Text:input},Options{Mode:Raw,Color:true}))!=input { t.Fatal("raw changed") }
 }
}
