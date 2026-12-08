package rodlog

import (
 "regexp"
 "strings"
)

var renderedSeverityBadge = regexp.MustCompile(`^([ \t]*)(\x1b\[[0-9;]+;1;7m)(INFO|NOTICE|WARN|WARNING|ERROR|FATAL|SUCCESS|DEBUG|TRACE)(\x1b\[0m)`)

// layoutSeverityBadge adds presentation-only padding to a rendered severity label.
func layoutSeverityBadge(line string) string {
 m := renderedSeverityBadge.FindStringSubmatchIndex(line)
 if m == nil { return line }
 label := line[m[6]:m[7]]
 return line[:m[4]] + line[m[4]:m[5]] + " " + label + strings.Repeat(" ",8-len(label)) + line[m[8]:]
}
