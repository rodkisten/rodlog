package ui

// Annotation presents a semantic marker and label without coloring the message.
func Annotation(role Role, marker, label, message string) Node {
 spans := []Span{{Text:"  ",Role:Text}}
 if marker != "" { spans = append(spans, Span{Text:marker+" ",Role:role}) }
 if label != "" { spans = append(spans, Span{Text:label+" ",Role:role}) }
 spans = append(spans, Span{Text:message+"\n",Role:Text})
 return Line(Diagnostic,Text,spans...)
}

// Comparison presents expected and received values with shared semantic roles.
func Comparison(expected, received string) Node {
 return Node{Kind:Diagnostic,Children:[]Node{
  Line(Diagnostic,Text,Span{Text:"  Expected: ",Role:Text},Span{Text:expected,Role:Success},Span{Text:"\n",Role:Text}),
  Line(Diagnostic,Text,Span{Text:"  Received: ",Role:Text},Span{Text:received,Role:Error},Span{Text:"\n",Role:Text}),
 }}
}
