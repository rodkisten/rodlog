package rodlog

import (
 "fmt"
 "io"
 "regexp"
 "strings"
)

var progressPattern = regexp.MustCompile(`^(?:(#[0-9]+)\s+[0-9]+(?:\.[0-9]+)?\s+)?\s*(Downloading|Downloaded|Compiling|Installing|Adding|Uploading|Processing|Checking)\s+(.+)$`)

type progressGroup struct {
 step, operation string
 count int
}

// aggregateProgress groups only consecutive recognized progress records.
func (sp *streamProcessor) aggregateProgress(text string) (bool, error) {
 if sp.opts.Detail != DetailCompact || sp.opts.Mode != Transform || sp.renderer != nil {
  return false, nil
 }
 clean := strings.TrimSpace(text)
 m := progressPattern.FindStringSubmatch(clean)
 if m == nil || classifyPlain(clean) == Error || classifyPlain(clean) == Warning {
  return false, sp.flushProgress()
 }
 if sp.progress.count > 0 && (sp.progress.step != m[1] || sp.progress.operation != m[2]) {
  if err := sp.flushProgress(); err != nil { return false, err }
 }
 sp.progress.step, sp.progress.operation = m[1], m[2]
 sp.progress.count++
 if sp.progress.count >= 20 { return true, sp.flushProgress() }
 return true, nil
}

func (sp *streamProcessor) flushProgress() error {
 p := sp.progress
 if p.count == 0 { return nil }
 sp.progress = progressGroup{}
 prefix := ""
 if p.step != "" { prefix = p.step + " " }
 line := fmt.Sprintf("%s%s: %d items\n", prefix, p.operation, p.count)
 if sp.opts.Color { line = "\x1b[36m" + strings.TrimSuffix(line, "\n") + "\x1b[0m\n" }
 _, err := io.WriteString(sp.dst, wrapViewport(line, sp.opts.ViewportWidth))
 return err
}
