package ui

import "fmt"

// TestCase describes an observed test outcome, with optional details.
type TestCase struct {
 Name string
 Role Role
 Duration string
 Details []Node
}

// TestSuite renders observed cases without inventing missing test names or totals.
func TestSuite(name string, cases ...TestCase) Node {
 children := make([]Node,0,len(cases))
 for _, c := range cases {
  label := Glyph(c.Role,false)+" "+c.Name
  spans := []Span{{Text:label,Role:c.Role}}
  if c.Duration!="" { spans=append(spans,Span{Text:" · "+c.Duration,Role:Muted}) }
  node:=Line(Result,c.Role,spans...)
  if len(c.Details)>0 { node=Stack(0,append([]Node{node},c.Details...)...) }
  children=append(children,node)
 }
 return Tree(StepLine(name),children...)
}

// TestTotals represents counts explicitly supplied by a runner.
func TestTotals(passed, failed, skipped int) Node {
 return Inline(" · ",ResultLine(Success,fmt.Sprintf("%d passed",passed)),ResultLine(Error,fmt.Sprintf("%d failed",failed)),ResultLine(Warning,fmt.Sprintf("%d skipped",skipped)))
}
