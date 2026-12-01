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
 if err:=saveCompletionIndex(path,completion.Index{"cargo::subcommands":{"metadata"}});err!=nil {t.Fatal(err)}
 choices:=subcommandChoices([]string{"-c","cargo metadat"},"")
 if len(choices)==0 || choices[0].Name!="metadata" {t.Fatalf("unexpected choices: %+v",choices)}
}

func TestGitCandidateContamination(t *testing.T) {
 choices := filterGitChoices([]CommandChoice{{Name:"creator"},{Name:"creatordate"},{Name:"color"},{Name:"checkout"}})
 if len(choices)!=1 || choices[0].Name!="checkout" { t.Fatalf("unexpected choices: %+v",choices) }
 if got:=nativeSubcommandCorrection("git","chekotu","The most similar command is\n checkout");got!="checkout" {t.Fatalf("unexpected native correction: %q",got)}
}
