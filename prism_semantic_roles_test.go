package rodlog

import (
 "strings"
 "testing"

 "github.com/rodkisten/rodlog/ui"
)

func TestPrismSemanticRoles(t *testing.T) {
 palette := prismTerminal(SemanticColors{}, true).Palette
 if palette[ui.PackageAdded] != palette[ui.Success] || palette[ui.PackageRemoved] != palette[ui.Error] {
  t.Fatal("package change colors diverge from status colors")
 }
 if palette[ui.File] != palette[ui.URL] || !strings.Contains(palette[ui.File], "4") {
  t.Fatal("file and URL must share underline style")
 }
 for _, line := range []string{"+ react 19.3.0\n", "- react 19.3.0\n"} {
  got, ok := renderPrismPackages(line, PNPM, Options{Color:true})
  if !ok || !strings.Contains(got, "react") || !strings.Contains(got, "19.3.0") {
   t.Fatalf("package change lost: %q", got)
  }
 }
}
