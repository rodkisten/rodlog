package ui

import (
 "strings"
 "testing"
)

func TestSuiteLayout(t *testing.T) {
 terminal:=Terminal{}
 got:=terminal.Render(TestSuite("Go test",TestCase{Name:"TestAdd",Role:Success,Duration:"1ms"},TestCase{Name:"TestCart",Role:Error,Details:[]Node{Comparison("4","3")}}))
 for _, want:=range []string{"Go test","├─ ✓ TestAdd · 1ms","╰─ ✕ TestCart","Expected:","Received:"} {
  if !strings.Contains(got,want) { t.Fatalf("missing %q in %q",want,got) }
 }
 if got:=terminal.Render(TestTotals(1,2,3)); got!="1 passed · 2 failed · 3 skipped" { t.Fatal(got) }
}
