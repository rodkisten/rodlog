package main
import "testing"
func TestNestedBufferRecovery(t *testing.T) {
 for _,tc:=range []struct{source,want string}{
 {"git remtoe renmae","git remote rename"},
 {"git remtoe  renmae origin upstream","git remote  rename origin upstream"},
 {"git remote renmae",""},
 {"git remtoe renmae > out",""},
 } {if got:=nestedBufferRecovery(tc.source);got!=tc.want {t.Errorf("%q: got %q want %q",tc.source,got,tc.want)}}
}
