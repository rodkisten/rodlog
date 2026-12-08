package ui

import "testing"

func TestTerminalRendering(t *testing.T) {
 n := Line(Command, Primary, Span{Text:"pnpm"}, Span{Text:"  ",Role:Text}, Span{Text:"build\n",Role:Success})
 terminal := Terminal{Palette:Palette{Primary:"36",Success:"32"}}
 if got := terminal.Render(n); got != "pnpm  build\n" { t.Fatalf("plain: %q",got) }
 terminal.Color = true
 if got := terminal.Render(n); got != "\x1b[36mpnpm\x1b[0m  \x1b[32mbuild\x1b[0m\n" { t.Fatalf("color: %q",got) }
}
