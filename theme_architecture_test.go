package rodlog

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "strconv"
 "testing"
)

// Start with migrated renderers; expand this contract as legacy files migrate.
func TestSemanticRendererColorContract(t *testing.T) {
 literal := regexp.MustCompile(`^(#[0-9a-fA-F]{6}|3[0-9]|9[0-7]|(?:38|48);[25];[0-9;]+)$`)
 for _, path := range []string{"highlight.go","docker_highlight.go","prism_theme.go","aggregate_colors.go","ui/origin.go","preset.go","layout.go","shell_render.go","diagnostic_render.go","pnpm_render.go","prism_source.go","prism_metrics.go","prism_summary.go","badge_layout.go","card_layout.go"} {
  fset:=token.NewFileSet()
  file,err:=parser.ParseFile(fset,path,nil,0)
  if err!=nil { t.Fatal(err) }
  ast.Inspect(file,func(node ast.Node) bool {
   value,ok:=node.(*ast.BasicLit)
   if !ok || value.Kind!=token.STRING { return true }
   raw,err:=strconv.Unquote(value.Value)
   if err==nil && literal.MatchString(raw) {
    t.Errorf("%s: literal color %q; use semantic roles",fset.Position(value.Pos()),raw)
   }
   return true
  })
 }
}
