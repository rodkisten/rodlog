package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestFaintDiffRGB(t *testing.T) {
 for _, input:=range []string{"\x1b[38;2;255;255;255mtext\x1b[0m","\x1b[38;5;231mtext\x1b[0m","\x1b[1;97mtext\x1b[0m"} {
  got:=faintDiffSyntax(input)
  if !strings.Contains(got,"\x1b[38;2;129;133;139mtext") || ansi.Strip(got)!="text" {t.Fatal(got)}
 }
}
