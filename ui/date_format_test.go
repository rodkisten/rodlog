package ui

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestSemanticDatePresentation(t *testing.T) {
 n := Line(Result, Text, Span{Text:"2026-12-14\r\n", Role:Date})
 for layout, want := range map[string]string{"dd/mm/yy":"14/12/26", "dd/mm/yyyy":"14/12/2026", "raw":"2026-12-14"} {
  term := Terminal{Color:true, Palette:Palette{Date:"34"}, DateLayout:layout}
  if got := ansi.Strip(term.Render(n)); got != want+"\r\n" { t.Fatalf("%s: %q",layout,got) }
  term.Color = false
  if term.Render(n) != n.PlainText() { t.Fatal("raw text changed") }
 }
}
