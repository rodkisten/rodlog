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
