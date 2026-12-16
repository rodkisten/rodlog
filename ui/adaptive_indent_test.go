package ui

import "testing"

func TestAdaptiveIndent(t *testing.T) {
 for _, tc:=range []struct{width int;want string}{{32,"    code\tvalue"},{58,"    code\tvalue"},{80,"      code\tvalue"},{120,"        code\tvalue"},{0,"\t\tcode\tvalue"}} {
  if got:=AdaptiveIndent("\t\tcode\tvalue",tc.width);got!=tc.want {t.Fatalf("%d: %q",tc.width,got)}
 }
}
