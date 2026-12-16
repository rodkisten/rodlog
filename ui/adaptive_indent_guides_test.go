package ui

import "testing"

func TestAdaptiveIndentGuides(t *testing.T) {
 guide,code:=AdaptiveIndentGuides("\t\t  return x\ty",58)
 if guide!="│ │   " || code!="return x\ty" {t.Fatalf("%q %q",guide,code)}
 guide,code=AdaptiveIndentGuides("\tcode",0)
 if guide!="" || code!="\tcode" {t.Fatal(guide,code)}
}
