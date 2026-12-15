package ui

import (
	"strings"
	"testing"
	"time"
)

func TestLiveProgressLifecycle(t *testing.T) {
	m:=NewLiveProgress(48)
	m.Start("Compiling")
	next,cmd:=m.Update(LiveTick(time.Now()))
	if next.Phase==m.Phase || cmd==nil { t.Fatal("animation did not advance") }
	m.SetPercent(1.5)
	if !m.Task.Known || m.Task.Percent!=1 { t.Fatal("invalid percent") }
	m.Finish(false)
	if !strings.Contains(m.View(),"Compiling") { t.Fatal("missing title") }
	if _,cmd:=m.Update(LiveTick(time.Now()));cmd!=nil { t.Fatal("finished task still animates") }
}
