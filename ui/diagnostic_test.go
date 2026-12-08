package ui

import "testing"

func TestDiagnosticBody(t *testing.T) {
 terminal := Terminal{}
 if got := terminal.Render(Annotation(Info,"↳","note:","original message")); got != "  ↳ note: original message\n" { t.Fatalf("annotation: %q",got) }
 if got := terminal.Render(Comparison("string","number")); got != "  Expected: string\n  Received: number\n" { t.Fatalf("comparison: %q",got) }
}
