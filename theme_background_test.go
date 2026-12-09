package rodlog

import "testing"

func TestPaletteBackground(t *testing.T) {
 for input,want:=range map[string]string{"30":"40","37":"47","90":"100","97":"107","38;2;1;2;3":"48;2;1;2;3","38;5;42":"48;5;42","1;31":"1;31"} {
  if got:=PaletteBackground(input);got!=want { t.Errorf("%s: got %s want %s",input,got,want) }
 }
}
