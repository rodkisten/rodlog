package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestGitCommitLinks(t *testing.T) {
 s:=TerminalStream{GitRemote:"git@github.com:rodkisten/rodlog.git"}
 line:="Updating b1a3272..a056c2a\r\n"
 got,ok:=s.linkGitCommits(line)
 if !ok || ansi.Strip(got)!=line || !strings.Contains(got,"https://github.com/rodkisten/rodlog/commit/a056c2a") {t.Fatal(got)}
 s.linkGitCommits("From https://gitlab.com/team/project.git\n")
 got,ok=s.linkGitCommits(line)
 if !ok || !strings.Contains(got,"https://gitlab.com/team/project/-/commit/b1a3272") {t.Fatal(got)}
 if _,ok:=s.linkGitCommits("cache abcdef123456\n");ok {t.Fatal("unrelated hash linked")}
 s.NoCommitLinks=true
 if _,ok:=s.linkGitCommits(line);ok {t.Fatal("disabled link")}
}
