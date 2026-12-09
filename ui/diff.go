package ui

// DiffLine preserves source indentation and existing syntax highlighting.
func DiffLine(added bool, source string) Node {
 role, marker := Error, "-"
 if added { role, marker = Success, "+" }
 return Line(Diagnostic,Text,Span{Text:"    ",Role:Text},Span{Text:marker,Role:role},Span{Text:" "+source+"\n",Role:Text})
}
