package ui

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestStatusBadgeWidth(t *testing.T) {
 terminal:=Terminal{Color:true,Palette:Palette{Error:"31"}}
 for _,label:=range []string{"INFO","WARN","ERROR","WARNING","SUCCESS","PASS","FAIL"}{
  if got:=ansi.StringWidth(terminal.StatusBadge(label,Error));got!=9{t.Fatalf("%s: %d",label,got)}
  if got:=(Terminal{}).StatusBadge(label,Error);got!=label{t.Fatal(got)}
 }
}
