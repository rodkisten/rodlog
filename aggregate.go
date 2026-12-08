package rodlog

import (
 "fmt"
 "io"
 "os"
 "regexp"
 "strconv"
 "strings"
 "github.com/rodkisten/rodlog/ui"
)

var workspaceProgressPrefix = regexp.MustCompile(`^(@?[[:alnum:]_.-]+(?:/[[:alnum:]_.-]+)?(?::[[:alnum:]_.-]+)?):\s+(.+)$`)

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
 itemCounts map[string]int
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
 if p.itemCounts == nil { p.itemCounts = make(map[string]int) }
 if p.itemCounts[m[3]] == 0 { p.items = append(p.items, m[3]) }
 p.itemCounts[m[3]]++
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
 if p.count > len(p.items) && len(p.items) > 0 { line += fmt.Sprintf(" · %d unique", len(p.items)) }
 if p.matched > 0 { line += fmt.Sprintf(" · %d matched", p.matched) }
 if os.Getenv("GITHUB_ACTIONS") == "true" && p.count > 1 {
  _, err := fmt.Fprintf(sp.dst, "::group::%s\n%s\n::endgroup::\n", line, safeGroupItems(wrapViewport("Items: " + strings.Join(progressItemLabels(p), ", "), sp.opts.ViewportWidth)))
  return err
 }
 if p.count > 1 {
  role := ui.Info
  if _, ok := lifecycleEnds[p.operation]; ok { role = ui.Success }
  label := fmt.Sprintf("%s%s: %d items", prefix, p.operation, p.count)
  metadata := strings.TrimPrefix(strings.TrimPrefix(line,label)," · ")
  line = prismTerminal(sp.opts.SemanticColors,sp.opts.Color).Render(ui.StatusLine(ui.Progress,role,label,metadata,sp.opts.ASCIISymbols))
 } else {
  line += "\n"
  if sp.opts.Color { line = colorProgressLine(line, p.step, p.operation, sp.opts.SemanticColors) }
 }
 _, err := io.WriteString(sp.dst, wrapViewport(line, sp.opts.ViewportWidth))
 return err
}

// Prefix every detail line so untrusted package names cannot become CI commands.
func safeGroupItems(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }

 // progressItemLabels preserves first-seen order and reports exact repeat counts.
func progressItemLabels(p progressGroup) []string {
 labels := make([]string, 0, len(p.items))
 for _, item := range p.items {
  label := item
  if n := p.itemCounts[item]; n > 1 { label += fmt.Sprintf(" ×%d", n) }
  labels = append(labels, label)
 }
 return labels
}
