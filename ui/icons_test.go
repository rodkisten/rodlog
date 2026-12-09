package ui

import "testing"

func TestStatusLineAlignment(t *testing.T) {
 for _, tc := range []struct{ ascii bool; want string }{
  {false,"✓ Done\n  2 matched\n"},
  {true,"[ok] Done\n     2 matched\n"},
 } {
  got := StatusLine(Progress,Success,"Done","2 matched",tc.ascii).PlainText()
  if got != tc.want { t.Errorf("alignment: %q",got) }
 }
}
