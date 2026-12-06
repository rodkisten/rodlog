package main

import (
 "encoding/json"
 "io"

 "github.com/rodkisten/rodlog"
)

type overviewEvent struct {
 Sequence uint64 `json:"sequence"`
 Tool rodlog.Tool `json:"tool"`
 Level rodlog.Level `json:"level"`
 Text string `json:"text"`
 Diagnostic *rodlog.Diagnostic `json:"diagnostic,omitempty"`
 DiagnosticOccurrence int `json:"diagnosticOccurrence,omitempty"`
 Semantic *rodlog.BuildEvent `json:"semantic,omitempty"`
}

func normalizeOverviewEvents(events []rodlog.Event) []overviewEvent {
 out:=make([]overviewEvent,0,len(events))
 for _,e:=range events {
  out=append(out,overviewEvent{Sequence:e.Sequence,Tool:e.Tool,Level:e.Level,Text:e.Text,Diagnostic:e.Diagnostic,DiagnosticOccurrence:e.DiagnosticOccurrence,Semantic:e.Semantic})
 }
 return out
}

// writeOverview is the shared envelope for command and recovery reports.
func writeOverview(w io.Writer,title,status string,components []map[string]any,legacy map[string]any) error {
 payload:=make(map[string]any,len(legacy)+5)
 for key,value:=range legacy {payload[key]=value}
 payload["type"]="overview"
 payload["schema_version"]=1
 payload["title"]=title
 payload["status"]=status
 payload["components"]=components
 return json.NewEncoder(w).Encode(payload)
}
