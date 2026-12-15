package rodlog

import (
	"strings"
	"testing"
)

func TestTerminalResponsivePackageProgress(t *testing.T) {
	line := "Progress: resolved 512, reused 470, downloaded 42, added 42, done\n"
	for _, width := range []int{40, 58, 80, 120} {
		got, ok := renderPrismPackages(line, PNPM, Options{Color: true, ViewportWidth: width})
		if !ok { t.Fatal("progress not recognized") }
		for _,row:=range strings.Split(got,"\n") {if !terminalFitsViewport(row,width-1){t.Fatalf("overflow at %d: %q",width,row)}}
		for _, count := range []string{"512", "470", "42", "done"} {
			if !strings.Contains(got, count) { t.Fatalf("missing %s", count) }
		}
	}
}
