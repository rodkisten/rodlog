package rodlog

import (
 "encoding/json"
 "regexp"
 "strings"
 "time"
)

const (
 Rolldown Tool = "rolldown"
 BuildLog Tool = "build-log"
)

type BuildEvent struct {
 Namespace string `json:"namespace,omitempty"`
 Kind string `json:"kind"`
 Label string `json:"label"`
 Level Level `json:"level"`
 DurationMs int64 `json:"durationMs,omitempty"`
 Metadata map[string]json.RawMessage `json:"metadata,omitempty"`
}

var namespacePattern = regexp.MustCompile(`^\[([A-Za-z0-9][A-Za-z0-9_.:/-]*)\]\s+(.+)$`)
var buildStepPattern = regexp.MustCompile(`^(STEP|PASS|DONE|INFO|SUCCESS|FAIL|FAILED|ERROR|WARN|WARNING)\s+(.+)$`)
var buildDurationPattern = regexp.MustCompile(`\((\d+(?:\.\d+)?(?:ms|s|m))\)$`)
var rolldownPattern = regexp.MustCompile(`^\[(MODULE_LEVEL_DIRECTIVE|PLUGIN_TIMINGS|UNRESOLVED_IMPORT|MISSING_EXPORT|CIRCULAR_DEPENDENCY)\]\s*(.+)$`)

func ParseBuildEvent(input string) *BuildEvent {
 if event := parseCloudflareTail(input); event != nil { return event }
 line := stripANSITrimmed(input)
 if m:=namespacePattern.FindStringSubmatch(line); m!=nil && parseRolldownDiagnostic(line)==nil {
  var metadata map[string]json.RawMessage
  if json.Unmarshal([]byte(m[2]), &metadata)==nil && metadata!=nil {
   event:=&BuildEvent{Namespace:m[1],Kind:"log.structured",Label:m[2],Level:Info,Metadata:metadata}
   for _,key:=range []string{"stage","message","msg"} {
    var label string
    if json.Unmarshal(metadata[key],&label)==nil && label!="" {event.Label=label;break}
   }
   var level string
   _=json.Unmarshal(metadata["level"],&level)
   switch strings.ToLower(level) {case "error","fatal":event.Level=Error;case "warn","warning":event.Level=Warning;case "success":event.Level=Success}
   return event
  }
  if event:=ParseBuildEvent(m[2]);event!=nil {event.Namespace=m[1];return event}
  return &BuildEvent{Namespace:m[1],Kind:"log.message",Label:m[2],Level:classifyPlain(m[2])}
 }
 if strings.HasPrefix(line,"$ ") { return &BuildEvent{Kind:"command.displayed",Label:strings.TrimPrefix(line,"$ "),Level:Info} }
 if m:=buildStepPattern.FindStringSubmatch(line); m!=nil {
  event:=&BuildEvent{Kind:"build."+strings.ToLower(m[1]),Label:m[2],Level:Info}
  switch m[1] { case "PASS","DONE","SUCCESS": event.Level=Success; case "FAIL","FAILED","ERROR":event.Level=Error; case "WARN","WARNING":event.Level=Warning }
  if d:=buildDurationPattern.FindStringSubmatch(event.Label); d!=nil { if duration,err:=time.ParseDuration(d[1]);err==nil {event.DurationMs=duration.Milliseconds();event.Label=strings.TrimSpace(strings.TrimSuffix(event.Label,d[0]))} }
  return event
 }
 return nil
}

func parseRolldownDiagnostic(input string) *Diagnostic {
 m:=rolldownPattern.FindStringSubmatch(stripANSITrimmed(input))
 if m==nil {return nil}
 level:=Warning
 if m[1]=="UNRESOLVED_IMPORT" || m[1]=="MISSING_EXPORT" {
  // These codes can be warnings or errors depending on configuration.
  level=Info
 }
 return &Diagnostic{Tool:Rolldown,Level:level,Code:m[1],Message:m[2]}
}
