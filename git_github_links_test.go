package rodlog

import (
 "testing"
 "strings"
 "github.com/charmbracelet/x/ansi"
)

func TestGitHubEntityLinks(t *testing.T) {
 s:=TerminalStream{GitRemote:"git@github.com:rodkisten/rodlog.git"}
 for _,path:=range []string{"pull/42","issues/128","actions/runs/49299684055","releases/tag/v1.2.0"} {
  target:="https://github.com/other/project/"+path
  line:="Created "+target+"\r\n"
  got,ok:=s.linkGitCommits(line)
  if !ok || ansi.Strip(got)!=line || !strings.Contains(got,"\x1b]8;;"+target+"\x1b") {t.Fatal(got)}
 }
 if _,ok:=s.linkGitCommits("random #42\n");ok {t.Fatal("ambiguous number linked")}
 got,ok:=s.linkGitCommits("gh: see other/project#42\n")
 if !ok || !strings.Contains(got,"https://github.com/other/project/issues/42") {t.Fatal(got)}
}
