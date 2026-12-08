package rodlog

import (
 "regexp"
 "encoding/json"
 "github.com/charmbracelet/x/ansi"
 "strings"
)

// Only recognize leading Prism status pills, not arbitrary ANSI content.
var prismPill = regexp.MustCompile(`^[ \t]*\x1b\[[0-9;]+;1;7m[ ]*(INFO|NOTICE|WARN|WARNING|ERROR|FATAL|SUCCESS|DEBUG|TRACE|STEP|DONE|PASS|FAIL|SKIP)[ ]*\x1b\[0m`)

type prismSpacing struct { previousPill bool; previousBlock bool; hasOutput bool; blank bool }

func (s *prismSpacing) apply(out []byte) []byte {
 if len(out)==0 { return out }
 clean := strings.TrimSpace(ansi.Strip(string(out)))
 block := json.Valid([]byte(clean)) && (strings.HasPrefix(clean,"{") || strings.HasPrefix(clean,"["))
 var b strings.Builder
 if block && s.hasOutput && !s.blank { b.WriteByte('\n') }
 for _, line := range strings.SplitAfter(string(out),"\n") {
  if line=="" { continue }
  pill := prismPill.MatchString(line)
  section := pill && strings.Contains(ansi.Strip(line), "STEP ")
  if b.Len()==0 && s.hasOutput && !s.blank && (s.previousBlock || section) && strings.TrimSpace(line)!="" { b.WriteByte('\n') } else if pill && s.previousPill { b.WriteByte('\n') }
  b.WriteString(line)
  s.previousPill = pill && strings.HasSuffix(line,"\n")
  s.hasOutput = true
  s.blank = strings.TrimSpace(line)==""
  s.previousBlock = false
 }
 s.previousBlock = block
 return []byte(b.String())
}
