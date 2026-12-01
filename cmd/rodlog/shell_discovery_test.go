package main

import (
 "path/filepath"
 "strings"
 "testing"

 "github.com/rodkisten/rodlog/completion"
)

func TestCheckoutDiscovery(t *testing.T) {
 t.Setenv("RODLOG_COMPLETION_CACHE", filepath.Join(t.TempDir(), "missing.json"))
 args := []string{"-c", "git chekout"}
 choices := subcommandChoices(args, "")
 if len(choices)==0 || choices[0].Name!="checkout" { t.Fatalf("unexpected choices: %+v", choices) }
 if got:=subcommandCorrection(args, "git: 'chekout' is not a git command. See 'git --help'."); !strings.Contains(got,"git checkout") { t.Fatalf("unexpected correction: %q",got) }
}

func TestCuratedAndCompletionMerge(t *testing.T) {
 path:=filepath.Join(t.TempDir(),"index.json")
 t.Setenv("RODLOG_COMPLETION_CACHE",path)
 if err:=saveCompletionIndex(path,completion.Index{"git::subcommands":{"worktree"}});err!=nil {t.Fatal(err)}
 choices:=subcommandChoices([]string{"-c","git worktre"},"")
 if len(choices)==0 || choices[0].Name!="worktree" {t.Fatalf("unexpected choices: %+v",choices)}
}
