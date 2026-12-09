package rodlog

import (
 "fmt"
 "io"
 "sort"

 "github.com/alecthomas/chroma/v2"
 "github.com/alecthomas/chroma/v2/formatters"
 "github.com/alecthomas/chroma/v2/lexers"
 "github.com/alecthomas/chroma/v2/quick"
 "github.com/alecthomas/chroma/v2/styles"
)

var syntaxTokenRoles = map[string]chroma.TokenType{
 "keyword": chroma.Keyword,
 "string": chroma.LiteralString,
 "number": chroma.LiteralNumber,
 "comment": chroma.Comment,
 "function": chroma.NameFunction,
 "type": chroma.KeywordType,
 "operator": chroma.Operator,
 "punctuation": chroma.Punctuation,
 "name": chroma.Name,
 "constant": chroma.NameConstant,
}

func syntaxOverrideStyle(theme SyntaxTheme) (*chroma.Style, error) {
 if len(theme.Tokens)==0 { return nil,nil }
 name := theme.Style
 if name=="" { name="monokai" }
 base := styles.Get(name)
 if base==nil { return nil,fmt.Errorf("syntax.style: unknown style %q",name) }
 builder := base.Builder()
 names := make([]string,0,len(theme.Tokens))
 for name := range theme.Tokens { names=append(names,name) }
 sort.Strings(names)
 for _, name := range names {
  token,ok:=syntaxTokenRoles[name]
  if !ok { return nil,fmt.Errorf("syntax.tokens.%s: unknown token role",name) }
  value,err:=ColorSGR(theme.Tokens[name],false)
  if err!=nil { return nil,fmt.Errorf("syntax.tokens.%s: %w",name,err) }
  var r,g,b int
  n,err:=fmt.Sscanf(value,"38;2;%d;%d;%d",&r,&g,&b)
  if err!=nil || n!=3 || r<0 || r>255 || g<0 || g>255 || b<0 || b>255 || value!=fmt.Sprintf("38;2;%d;%d;%d",r,g,b) {
   return nil,fmt.Errorf("syntax.tokens.%s: expected RGB color",name)
  }
  builder.Add(token,fmt.Sprintf("#%02x%02x%02x",r,g,b))
 }
 return builder.Build()
}

func highlightSyntaxTokens(out io.Writer,text,language,formatter,style string,theme SyntaxTheme) error {
 custom,err:=syntaxOverrideStyle(theme)
 if err!=nil { return err }
 if custom==nil { return quick.Highlight(out,text,language,formatter,style) }
 lexer:=lexers.Get(language)
 if lexer==nil { lexer=lexers.Fallback }
 iterator,err:=lexer.Tokenise(nil,text)
 if err!=nil { return err }
 return formatters.Get(formatter).Format(out,custom,iterator)
}
