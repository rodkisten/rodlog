package ui

import (
 "testing"
 "strings"
 "github.com/charmbracelet/x/ansi"
)

func TestResponsiveProcessBadge(t *testing.T) {
 term:=Terminal{Color:true}
 palette:=DefaultOriginPalette()
 narrow:=term.ResponsiveProcessBadge(PNPM,"SUCCESS",Success,palette,40)
 wide:=term.ResponsiveProcessBadge(PNPM,"SUCCESS",Success,palette,120)
 if ansi.StringWidth(narrow)>=ansi.StringWidth(wide) {t.Fatal("expected compact badge")}
 for _,label:=range []string{"PNPM","SUCCESS"} {if !strings.Contains(ansi.Strip(narrow),label) {t.Fatal(label)}}
}
