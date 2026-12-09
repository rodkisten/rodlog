package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestSyntaxTokenTheme(t *testing.T) {
 theme:=SyntaxTheme{Style:"monokai",Tokens:map[string]string{"keyword":"#123456"}}
 first,err:=syntaxOverrideStyle(theme)
 if err!=nil { t.Fatal(err) }
 second,err:=syntaxOverrideStyle(theme)
 if err!=nil || first!=second { t.Fatal("style cache miss",err) }
 source:="return"
 got,err:=SyntaxHighlightWithTheme(source,"go",theme)
 if err!=nil || ansi.Strip(got)!=source || !strings.Contains(got,"38;2;18;52;86") { t.Fatalf("highlight: %q %v",got,err) }
}

func TestInvalidSyntaxTokenTheme(t *testing.T) {
 for _,tokens:=range []map[string]string{{"unknown":"#123456"},{"keyword":"bad"}} {
  if _,err:=ParseSyntaxTheme(SyntaxTheme{Tokens:tokens});err==nil { t.Fatal("accepted invalid token",tokens) }
 }
}
