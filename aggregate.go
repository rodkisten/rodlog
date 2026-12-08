package rodlog

import (
 "fmt"
 "io"
 "os"
 "regexp"
 "strconv"
 "strings"
)

var workspaceProgressPrefix = regexp.MustCompile(`^(@?[[:alnum:]_.-]+(?:/[[:alnum:]_.-]+)?(?::[[:alnum:]_.-]+)?):\s+(.+)package rodlog

import (
 "fmt"
 "io"
 "os"
 "regexp"
 "strconv"
 "strings"
)

)

var progressPattern = regexp.MustCompile(`^(?:(#[0-9]+)\s+[0-9]+(?:\.[0-9]+)?\s+)?\s*(Downloading|Downloaded|Compiling|Compiled|Installing|Installed|Building|Built|Adding|Uploading|Processing|Checking)\s+(.+)$`)

var progressSize = regexp.MustCompile(`\(([0-9]+(?:\.[0-9]+)?)\s*(B|KiB|MiB|GiB|KB|MB|GB)\)$`)

type progressGroup struct {
 step, operation string
 count int
 bytes float64
 sized int
 matched int
 last string
 items []string
}

type progressKey struct { step, operation string }

// aggregateProgress groups interleaved records by source and operation.
func (sp *streamProcessor) aggregateProgress(text string) (bool, error) {
 if sp.opts.Detail != DetailCompact || sp.opts.Mode != Transform || sp.renderer != nil {
  return false, nil
 }
 clean := strings.TrimSpace(text)
 source := ""
 if parts := workspaceProgressPrefix.FindStringSubmatch(clean); parts != nil {
  source, clean = parts[1], parts[2]
 }
 m := progressPattern.FindStringSubmatch(clean)
 if m == nil || classifyPlain(clean) == Error || classifyPlain(clean) == Warning {
  return false, sp.flushProgress()
 }
 step := strings.TrimSpace(source + " " + m[1])
 key := progressKey{step, m[2]}
 if sp.progress == nil { sp.progress = make(map[progressKey]*progressGroup) }
 p := sp.progress[key]
 if p == nil {
  if len(sp.progress) >= 32 { if err := sp.flushProgress(); err != nil { return false, err } }
  p = &progressGroup{step: key.step, operation: key.operation}
  sp.progress[key] = p
  sp.progressOrder = append(sp.progressOrder, key)
 }
 p.count++
 if sp.lifecycle.observe(step, m[2], m[3]) { p.matched++ }
 p.last = m[3]
 p.items = append(p.items, m[3])
 if size := progressSize.FindStringSubmatch(m[3]); size != nil {
  value, err := strconv.ParseFloat(size[1], 64)
  if err == nil {
   units := map[string]float64{"B":1,"KiB":1024,"MiB":1048576,"GiB":1073741824,"KB":1000,"MB":1000000,"GB":1000000000}
   p.bytes += value * units[size[2]]
   p.sized++
  }
 }
 if p.count >= 20 { return true, sp.flushProgress() }
 return true, nil
}

func (sp *streamProcessor) flushProgress() error {
 for _, key := range sp.progressOrder {
  if err := sp.renderProgress(*sp.progress[key]); err != nil { return err }
 }
 clear(sp.progress)
 sp.progressOrder = nil
 return nil
}

func (sp *streamProcessor) renderProgress(p progressGroup) error {
 if p.count == 0 { return nil }
 prefix := ""
 if p.step != "" { prefix = p.step + " " }
 line := fmt.Sprintf("%s%s: %d items", prefix, p.operation, p.count)
 if p.count == 1 { line = prefix + p.operation + " " + p.last } else if p.sized > 0 { line += fmt.Sprintf(" · %.1f MiB (%d sized)", p.bytes/1048576, p.sized) }
 if p.matched > 0 { line += fmt.Sprintf(" · %d matched", p.matched) }
 if os.Getenv("GITHUB_ACTIONS") == "true" && p.count > 1 {
  _, err := fmt.Fprintf(sp.dst, "::group::%s\n%s\n::endgroup::\n", line, safeGroupItems(wrapViewport("Items: " + strings.Join(p.items, ", "), sp.opts.ViewportWidth)))
  return err
 }
 line += "\n"
 if sp.opts.Color { line = "\x1b[36m" + strings.TrimSuffix(line, "\n") + "\x1b[0m\n" }
 _, err := io.WriteString(sp.dst, wrapViewport(line, sp.opts.ViewportWidth))
 return err
}

// Prefix every detail line so untrusted package names cannot become CI commands.
func safeGroupItems(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }
