package ui

import "strings"

// Stack separates components with a configurable number of blank lines.
func Stack(gap int, children ...Node) Node {
 if gap < 0 { gap = 0 }
 if gap > 4 { gap = 4 }
 return Node{Kind: Kind("stack"), Children: append([]Node(nil), children...), Layout: "stack", Gap: gap}
}

// Inline joins components with a literal separator.
func Inline(separator string, children ...Node) Node {
 return Node{Kind: Kind("inline"), Children: append([]Node(nil), children...), Layout: "inline", Separator: separator}
}

// Tree joins a heading and its children with terminal-independent hierarchy.
func Tree(heading Node, children ...Node) Node {
 return Node{Kind: Kind("tree"), Children: append([]Node{heading}, children...), Layout: "tree"}
}

func (t Terminal) renderLayout(n Node) string {
 parts := make([]string, 0, len(n.Children))
 for _, child := range n.Children { parts = append(parts, strings.TrimRight(t.Render(child), "\r\n")) }
 switch n.Layout {
 case "stack": return strings.Join(parts, strings.Repeat("\n", n.Gap+1))
 case "inline": return strings.Join(parts, n.Separator)
 case "tree":
  if len(parts)==0 { return "" }
  var out strings.Builder
  out.WriteString(parts[0])
  for i, part := range parts[1:] {
   last := i == len(parts)-2
   branch, continuation := "├─ ", "│  "
   if last { branch, continuation = "╰─ ", "   " }
   for j, line := range strings.Split(part,"\n") {
    prefix := continuation
    if j==0 { prefix=branch }
    out.WriteByte('\n')
    out.WriteString(t.Render(Line(Kind("connector"),Border,Span{Text:prefix})))
    out.WriteString(line)
   }
  }
  return out.String()
 }
 return ""
}
