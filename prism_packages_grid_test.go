package rodlog

import (
	"strings"
	"testing"
	"github.com/charmbracelet/x/ansi"
)

func TestPNPMResponsiveGrid(t *testing.T) {
	line := "Progress: resolved 1482, reused 1401, downloaded 81, added 42, done\r\n"
	for _,width:=range []int{24,40,58,80,120} {
		got,ok:=renderPrismPackages(line,PNPM,Options{Color:true,ViewportWidth:width})
		if !ok { t.Fatal("not recognized") }
		for _,row:=range strings.Split(strings.TrimSuffix(got,"\r\n"),"\r\n") {
			if !terminalFitsViewport(row,width-1) { t.Fatalf("width %d: %q",width,row) }
		}
		for _,want:=range []string{"1482","1401","81","42","done"} {
			if !strings.Contains(ansi.Strip(got),want) { t.Fatalf("missing %s",want) }
		}
	}
}
