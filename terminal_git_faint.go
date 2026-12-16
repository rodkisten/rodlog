package rodlog

import "strings"

// Reapply faint after formatter resets, without changing visible source text.
func faintDiffSyntax(body string) string {
 body = strings.NewReplacer("\x1b[0m", "\x1b[0m\x1b[2m", "\x1b[m", "\x1b[m\x1b[2m", "\x1b[22m", "\x1b[22m\x1b[2m").Replace(body)
 return "\x1b[2m" + body + "\x1b[0m"
}
