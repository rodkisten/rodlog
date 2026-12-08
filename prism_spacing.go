package rodlog

import (
 "regexp"
 "strings"
)

// Only recognize leading Prism status pills, not arbitrary ANSI content.
var prismPill = regexp.MustCompile(`^[ \t]*\x1b\[[0-9;]+;1;7m[ ]*(INFO|NOTICE|WARN|WARNING|ERROR|FATAL|SUCCESS|DEBUG|TRACE|STEP|DONE|PASS|FAIL|SKIP)[ ]*\x1b\[0m`)

type prismSpacing struct { previousPill bool }

func (s *prismSpacing) apply(out []byte) []byte {
 if len(out)==0 { return out }
 var b strings.Builder
 for _, line := range strings.SplitAfter(string(out),"\n") {
  if line=="" { continue }
  pill := prismPill.MatchString(line)
  if pill && s.previousPill { b.WriteByte('\n') }
  b.WriteString(line)
  s.previousPill = pill && strings.HasSuffix(line,"\n")
 }
 return []byte(b.String())
}
