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
		if width < 80 && strings.Count(got, "\n") < 4 { t.Fatalf("missing compact rows at %d: %q", width, got) }
		for _, count := range []string{"512", "470", "42", "done"} {
			if !strings.Contains(got, count) { t.Fatalf("missing %s", count) }
		}
	}
}
