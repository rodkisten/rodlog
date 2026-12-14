package rodlog

import "testing"

func TestTerminalCellWidths(t *testing.T) {
	rows, ok := terminalCellWidths("\x1b[31m界a\x1b[0m\r\nabc\n")
	if !ok || len(rows) != 2 || rows[0] != 3 || rows[1] != 3 {
		t.Fatalf("unexpected widths: %v %v", rows, ok)
	}
	if terminalFitsViewport("界界\n", 3) || !terminalFitsViewport("界界\n", 4) {
		t.Fatal("wide character overflow not detected")
	}
	if _, ok := terminalCellWidths("\x1b[2J"); ok {
		t.Fatal("cursor control accepted")
	}
}

func TestTerminalPackageProgressCellBudget(t *testing.T) {
	line := "Progress: resolved 512, reused 470, downloaded 42, added 42, done\n"
	for _, width := range []int{40, 58, 80, 120} {
		got, ok := renderPrismPackages(line, PNPM, Options{Color: true, ViewportWidth: width})
		if !ok || !terminalFitsViewport(got, width) {
			t.Fatalf("progress exceeds %d cells: %q", width, got)
		}
	}
}
