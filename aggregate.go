package rodlog

import (
 "fmt"
 "io"
 "os"
 "regexp"
 "strconv"
 "strings"
)

var progressPattern = regexp.MustCompile(`^(?:(#[0-9]+)\s+[0-9]+(?:\.[0-9]+)?\s+)?\s*(Downloading|Downloaded|Compiling|Compiled|Installing|Installed|Building|Built|Adding|Uploading|Processing|Checking)\s+(.+)$`)

var progressSize = regexp.MustCompile(`\(([0-9]+(?:\.[0-9]+)?)\s*(B|KiB|MiB|GiB|KB|MB|GB)\)$`)

type progressGroup struct {
 step, operation string
 count int
 bytes float64
 sized int
 last string
 items []string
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
 sp.progress.last = m[3]
 sp.progress.items = append(sp.progress.items, m[3])
 if size := progressSize.FindStringSubmatch(m[3]); size != nil {
  value, err := strconv.ParseFloat(size[1], 64)
  if err == nil {
   units := map[string]float64{"B":1,"KiB":1024,"MiB":1048576,"GiB":1073741824,"KB":1000,"MB":1000000,"GB":1000000000}
   sp.progress.bytes += value * units[size[2]]
   sp.progress.sized++
  }
 }
 if sp.progress.count >= 20 { return true, sp.flushProgress() }
 return true, nil
}

func (sp *streamProcessor) flushProgress() error {
 p := sp.progress
 if p.count == 0 { return nil }
 sp.progress = progressGroup{}
 prefix := ""
 if p.step != "" { prefix = p.step + " " }
 line := fmt.Sprintf("%s%s: %d items", prefix, p.operation, p.count)
 if p.count == 1 { line = prefix + p.operation + " " + p.last } else if p.sized > 0 { line += fmt.Sprintf(" · %.1f MiB (%d sized)", p.bytes/1048576, p.sized) }
 if os.Getenv("GITHUB_ACTIONS") == "true" && p.count > 1 {
  _, err := fmt.Fprintf(sp.dst, "::group::%s\n%s\n::endgroup::\n", line, wrapViewport("Items: " + strings.Join(p.items, ", "), sp.opts.ViewportWidth))
  return err
 }
 line += "\n"
 if sp.opts.Color { line = "\x1b[36m" + strings.TrimSuffix(line, "\n") + "\x1b[0m\n" }
 _, err := io.WriteString(sp.dst, wrapViewport(line, sp.opts.ViewportWidth))
 return err
}
