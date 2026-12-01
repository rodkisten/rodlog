package main

import (
	"bytes"
	"io"

	"github.com/rodkisten/rodlog/diagnostics"
)

// scanShellDiagnostics reuses the streaming collector for replayed input.
// A read error discards the unfinished fragment, but preserves complete lines.
func scanShellDiagnostics(shell string, source io.Reader, status int) []diagnostics.Diagnostic {
	collector := stderrDiagnostics{shell: shell}
	var buffer [32 * 1024]byte
	for len(collector.set.items) < maxShellDiagnostics {
		n, err := source.Read(buffer[:])
		if n > 0 {
			collector.write(buffer[:n])
		}
		if err != nil {
			if err == io.EOF {
				collector.finishLine()
			}
			break
		}
		if n == 0 {
			// Avoid spinning on a reader that makes no progress.
			break
		}
	}
	return collector.set.withStatus(status)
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
