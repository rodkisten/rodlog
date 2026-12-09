package ui

import "testing"

func TestLinePreservesWhitespace(t *testing.T) {
 n := Line(Command, Primary, Span{Text:"pnpm",Role:Primary}, Span{Text:"  ",Role:Text}, Span{Text:"--filter",Role:Flag})
 if got := n.PlainText(); got != "pnpm  --filter" { t.Fatalf("changed text: %q",got) }
}
