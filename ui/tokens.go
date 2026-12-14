// Package ui defines Rodlog's renderer-independent visual vocabulary.
package ui

// Role describes meaning rather than a terminal color.
type Role string

const (
 Text Role = "text"
 Primary Role = "primary"
 Info Role = "info"
 Success Role = "success"
 Warning Role = "warning"
 Error Role = "error"
 Muted Role = "muted"
 Accent Role = "accent"
 Location Role = "location"
 Flag Role = "flag"
 Border Role = "border"
 Timestamp Role = "timestamp"
 Date Role = "date"
 Duration Role = "duration"
 Version Role = "version"
 AvailableVersion Role = "version.available"
 Size Role = "size"
 Number Role = "number"
 File Role = "file"
 URL Role = "url"
 PackageAdded Role = "package.added"
 PackageRemoved Role = "package.removed"
 PackageUpdated Role = "package.updated"
)

// Span preserves literal text, including whitespace, with a semantic role.
type Span struct {
 Text string
 Role Role
}

// Kind identifies a reusable visual component.
type Kind string

const (
 Step Kind = "step"
 Result Kind = "result"
 Command Kind = "command"
 Progress Kind = "progress"
 Diagnostic Kind = "diagnostic"
 Summary Kind = "summary"
)

// Node describes presentation without embedding terminal escape sequences.
type Node struct {
 Kind Kind
 Role Role
 Spans []Span
 Children []Node
 Layout string
 Gap int
 Separator string
}

// Line constructs a component from literal semantic spans.
func Line(kind Kind, role Role, spans ...Span) Node {
 return Node{Kind:kind, Role:role, Spans:append([]Span(nil), spans...)}
}

// PlainText returns the exact concatenated span content.
func (n Node) PlainText() string {
 var text string
 for _, span := range n.Spans { text += span.Text }
 return text
}
