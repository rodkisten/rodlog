package main

import (
	"bufio"
	"bytes"
	"io"

	"github.com/rodkisten/rodlog/diagnostics"
)

// scanShellDiagnostics reads bounded lines from the complete stderr spool.
// Oversized lines are skipped rather than interpreted as partial diagnostics.
func scanShellDiagnostics(shell string, source io.Reader, status int) []diagnostics.Diagnostic {
	reader := bufio.NewReaderSize(source, 64*1024)
	var set diagnosticSet
	for len(set.items) < maxShellDiagnostics {
		line, prefix, err := reader.ReadLine()
		if err != nil {
			break
		}
		if prefix {
			for prefix && err == nil {
				_, prefix, err = reader.ReadLine()
			}
			continue
		}
		set.add(shell, string(line))
	}
	return set.withStatus(status)
}

// stderrDiagnostics retains recognized lines across arbitrary write boundaries.
// The final process status is applied only after the child exits.
type stderrDiagnostics struct {
	shell     string
	pending   []byte
	oversized bool
	set       diagnosticSet
}

func (c *stderrDiagnostics) finishLine() {
	if !c.oversized && len(c.pending) > 0 {
		c.set.add(c.shell, string(c.pending))
	}
	c.pending = c.pending[:0]
	c.oversized = false
}

const maxStderrLineBytes = 64 * 1024

// write consumes newline-delimited chunks without retaining the caller's buffer.
// An oversized line is discarded until its next delimiter, never classified in fragments.
func (c *stderrDiagnostics) write(p []byte) {
	for len(p) > 0 && len(c.set.items) < maxShellDiagnostics {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			c.appendFragment(p)
			return
		}
		if !c.oversized && len(c.pending) == 0 && i <= maxStderrLineBytes {
			// Complete lines need no intermediate pending-buffer copy.
			c.set.add(c.shell, string(p[:i]))
		} else {
			c.appendFragment(p[:i])
			c.finishLine()
		}
		p = p[i+1:]
	}
}

func (c *stderrDiagnostics) appendFragment(p []byte) {
	if c.oversized {
		return
	}
	if len(p) > maxStderrLineBytes-len(c.pending) {
		c.oversized = true
		c.pending = c.pending[:0]
		return
	}
	c.pending = append(c.pending, p...)
}
