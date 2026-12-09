package rodlog

import (
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismCommandIntegrity(t *testing.T) {
 for _, source := range []string{"pnpm  --filter core build && go test ./...", "printf '%s' 'a | b' | cat", "git commit -m \"hello world\""} {
  if got := ansi.Strip(highlightShellCommandAST(source,Options{})); got != source { t.Errorf("command changed: %q != %q",got,source) }
 }
}
