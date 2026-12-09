package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestChromaNarrowViewport(t *testing.T){
 badge:=prismProcessBadge(Options{Color:true},ui.Docker,"ERROR",ui.Error)
 for _,width:=range []int{24,44,80,120}{
  got:=wrapPrismSurface(badge+" failed to resolve the package dependency\n",width)
  for _,line:=range strings.Split(got,"\n"){if ansi.StringWidth(line)>width{t.Fatalf("%d: %q",width,line)}}
  if width==24&&!strings.HasPrefix(got,badge+"\n  "){t.Fatal(got)}
 }
 if m:=prismPill.FindStringSubmatch(badge);len(m)!=2||m[1]!="ERROR"{t.Fatal(m)}
}

func TestChromaDecorativeRule(t *testing.T) {
 for _, width := range []int{24,44,80,120} {
  input := "\x1b[90m"+strings.Repeat("┄",160)+"\x1b[0m\n"
  got := wrapPrismSurface(input,width)
  if strings.Count(got,"\n")!=1 || ansi.StringWidth(strings.TrimSuffix(got,"\n"))!=width {
   t.Fatalf("width %d: %q",width,got)
  }
  if !strings.Contains(got,"\x1b[90m") || !strings.Contains(got,"\x1b[0m") { t.Fatal("lost ANSI styling") }
 }
}
