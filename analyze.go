package rodlog

// AnalyzeLine is the shared semantic entry point for streaming transports.
// The caller owns the previous tool context independently for each stream.
func AnalyzeLine(text string, configured, previous Tool) Event {
 tool:=configured
 if tool==Auto || tool=="" {
  tool=Detect(text)
  if tool==Generic && previous!="" {tool=previous}
 }
 event:=Event{Text:text,Tool:tool,Level:Classify(text),Semantic:ParseBuildEvent(text)}
 event.Diagnostic=ParseDiagnostic(tool,text)
 if event.Diagnostic!=nil {event.Level=event.Diagnostic.Level}
 return event
}
