package main

import (
 "encoding/json"
 "github.com/rodkisten/rodlog"
)

type orbRenderer struct { event orbEvent }

func (r orbRenderer) Render(event rodlog.Event) ([]byte,error) {
 data,err:=json.Marshal(map[string]interface{}{
 "type":"semantic.output","jobId":r.event.JobID,"commandId":r.event.CommandID,"stream":r.event.Stream,
 "tool":event.Tool,"level":event.Level,"text":event.Text,"diagnostic":event.Diagnostic,"semantic":event.Semantic,"sequence":event.Sequence,"diagnosticOccurrence":event.DiagnosticOccurrence,
 })
 if err!=nil{return nil,err}
 return append(data,'\n'),nil
}
