package rodlog

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestTerminalJSONIntegrity(t *testing.T) {
 for _, input := range []string{`{"fixes":[{"description":"hello world"}]}`, `[1,"two",null]`} {
  ev := Event{Text:input}
  got := Render(ev, Options{Mode:Transform})
  if !json.Valid(got) || !strings.Contains(string(got),"\n  ") {
   t.Fatalf("invalid pretty output: %q",got)
  }
  if raw := Render(ev, Options{Mode:Raw}); string(raw)!=input {
   t.Fatalf("raw changed: %q",raw)
  }
 }
}
