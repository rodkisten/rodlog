package ui

import "testing"

func TestDiffLine(t *testing.T) {
 terminal := Terminal{}
 if got := terminal.Render(DiffLine(false,"  old")); got != "    -   old\n" { t.Fatal(got) }
 if got := terminal.Render(DiffLine(true,"  new")); got != "    +   new\n" { t.Fatal(got) }
}
