package ui

import "testing"

func TestBadge(t *testing.T) {
 terminal := Terminal{Color:true,Palette:Palette{Error:"31"}}
 if got := terminal.Badge("ERROR",Error,1); got != "\x1b[31;1;7m ERROR \x1b[0m" { t.Fatalf("badge: %q",got) }
 terminal.Color = false
 if got := terminal.Badge("ERROR",Error,1); got != "ERROR" { t.Fatalf("plain: %q",got) }
}
