package ui

// StepLine represents an operation in progress.
func StepLine(label string) Node {
 return Line(Step, Info, Span{Text:label})
}

// ResultLine represents an operation outcome.
func ResultLine(role Role, label string) Node {
 return Line(Result, role, Span{Text:label})
}

// CommandLine preserves explicitly supplied command spans.
func CommandLine(spans ...Span) Node {
 return Line(Command, Primary, spans...)
}

// ProgressLine represents progress with an optional semantic origin.
func ProgressLine(origin, label string, role Role) Node {
 if origin == "" { return Line(Progress, role, Span{Text:label}) }
 return Line(Progress, role, Span{Text:origin,Role:Accent}, Span{Text:" ",Role:Text}, Span{Text:label})
}

// SummaryBlock composes already constructed result nodes.
func SummaryBlock(children ...Node) Node {
 return Node{Kind:Summary, Children:append([]Node(nil),children...)}
}
