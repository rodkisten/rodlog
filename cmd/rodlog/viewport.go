package main

import (
	"io"
	"os"
	"strconv"
	"strings"
)

// viewportColumns prefers the shell-provided COLUMNS value because it also
// works through wrappers such as SSH clients. Otherwise it asks the PTY.
func viewportColumns(w io.Writer) int {
	if raw := strings.TrimSpace(os.Getenv("COLUMNS")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			return n
		}
	}
	return terminalColumns(w)
}
