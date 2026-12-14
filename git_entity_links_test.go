package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestGitEntityLinks(t *testing.T) {
 s:=TerminalStream{GitRemote:"git@github.com:rodkisten/rodlog.git"}
 for line,target:=range map[string]string{
 "On branch feat/prism\n":"https://github.com/rodkisten/rodlog/tree/feat%2Fprism",
 "Your branch is up to date with 'origin/main'.\n":"https://github.com/rodkisten/rodlog/tree/main",
 "From https://gitlab.com/team/project.git\n":"https://gitlab.com/team/project",
 } {
  // Remote observation is tested separately to avoid map iteration order.
  s.commitBase="";s.commitRemoteSeen=false
  got,ok:=s.linkGitCommits(line)
  if !ok || ansi.Strip(got)!=line || !strings.Contains(got,"\x1b]8;;"+target+"\x1b") {t.Fatalf("%q: %q",line,got)}
 }
 s.linkGitCommits("From https://unknown.example/team/project.git\n")
 if _,ok:=s.linkGitCommits("On branch main\n");ok {t.Fatal("incorrect fallback repository")}
}
