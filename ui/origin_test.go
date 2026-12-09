package ui

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestProcessBadge(t *testing.T){
 palette:=DefaultOriginPalette()
 terminal:=Terminal{Color:true,Palette:Palette{Error:"31",Success:"32"}}
 for _,origin:=range []Origin{Go,Rust,TSC,PNPM,NPM,Docker,Vitest,Python,NodeJS,Shell,Orb,Generic}{
  got:=terminal.ProcessBadge(origin,"ERROR",Error,palette)
  if ansi.StringWidth(got)!=17 || !strings.Contains(ansi.Strip(got),string(origin)){t.Fatalf("%q",got)}
 }
 if got:=(Terminal{}).ProcessBadge(Go,"SUCCESS",Success,palette);got!="[GO | SUCCESS]"{t.Fatal(got)}
 palette[Go]="35"
 if DefaultOriginPalette()[Go]=="35"{t.Fatal("shared palette mutation")}
 if got:=terminal.ProcessBadge(Go,"ERROR",Error,palette);!strings.Contains(got,"\x1b[35;1;7m")||!strings.Contains(got,"\x1b[31;1;7m"){t.Fatal(got)}
}
