package main

import "testing"

func TestJoinedToolCandidate(t *testing.T) {
 for _,tc:=range []struct{input,want string;names []string}{
 {"install","install",[]string{"install","add"}},
 {"instal","install",[]string{"install","add"}},
 {"buid","build",[]string{"build","test"}},
 {"ps","ps",[]string{"ps","run"}},
 {"xyz","",[]string{"install","add"}},
 } {if got:=joinedToolCandidate(tc.input,tc.names);got!=tc.want {t.Errorf("%s: got %q want %q",tc.input,got,tc.want)}}
}

func TestJoinedNestedCandidate(t *testing.T) {
 for _,tc:=range []struct{tool,suffix,want string}{{"git","remoterename","git remote rename"},{"docker","composeup","docker compose up"},{"docker","composexyz",""}} {
 if got:=joinedNestedCandidate(tc.tool,tc.suffix);got!=tc.want {t.Errorf("%s: %q want %q",tc.suffix,got,tc.want)}
 }
}
