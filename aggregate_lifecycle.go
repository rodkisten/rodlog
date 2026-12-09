package rodlog

import "strings"

type lifecycleKey struct { source, operation, item string }
type lifecycleTracker struct { pending map[lifecycleKey]struct{} }

var lifecycleStarts = map[string]string{"Downloading":"download","Compiling":"compile","Installing":"install","Building":"build"}
var lifecycleEnds = map[string]string{"Downloaded":"download","Compiled":"compile","Installed":"install","Built":"build"}

func (t *lifecycleTracker) observe(source, operation, item string) bool {
 item = strings.TrimSpace(progressSize.ReplaceAllString(item, ""))
 if item == "" { return false }
 if kind, ok := lifecycleStarts[operation]; ok {
  if t.pending == nil { t.pending = make(map[lifecycleKey]struct{}) }
  if len(t.pending) >= 4096 { clear(t.pending) }
  t.pending[lifecycleKey{source,kind,item}] = struct{}{}
  return false
 }
 if kind, ok := lifecycleEnds[operation]; ok {
  key := lifecycleKey{source,kind,item}
  _, matched := t.pending[key]
  delete(t.pending,key)
  return matched
 }
 return false
}
