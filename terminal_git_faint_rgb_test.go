package rodlog

import "testing"

func TestFaintDiffRGB(t *testing.T) {
 if got:=faintDiffSyntax("\x1b[38;2;255;255;255mtext\x1b[0m");got!="\x1b[38;2;129;133;139mtext\x1b[0m" {t.Fatal(got)}
}
