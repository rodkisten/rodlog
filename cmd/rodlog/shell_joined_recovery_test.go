package main

import "testing"

func TestJoinedGitCandidate(t *testing.T) {
 names:=[]string{"commit","stash","status","checkout"}
 for _,tc:=range []struct{input,want string}{{"commit","git commit"},{"comkt","git commit"},{"stsh","git stash"},{"xyz",""}} {
  if got:=joinedGitCandidate(tc.input,names);got!=tc.want {t.Errorf("%s: %q want %q",tc.input,got,tc.want)}
 }
}
