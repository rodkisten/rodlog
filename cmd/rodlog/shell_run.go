package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/rodkisten/rodlog/diagnostics"
)

const stderrTailLimit = 64 * 1024

// stderrTail retains a bounded suffix in chronological order using a ring.
// The start index identifies the oldest byte; data grows lazily until full.
type stderrTail struct {
	data    []byte
	start   int
	dropped int
	partial bool
}

func (t *stderrTail) Write(p []byte) (int, error) {
	n := len(p)
	if n >= stderrTailLimit {
		cut := n - stderrTailLimit
		if cut > 0 {
			t.partial = p[cut-1] != '\n'
		} else if len(t.data) > 0 {
			t.partial = t.data[(t.start+len(t.data)-1)%len(t.data)] != '\n'
		}
		t.dropped += len(t.data) + cut
		t.data = append(t.data[:0], p[cut:]...)
		t.start = 0
		return n, nil
	}

	// Fill unused capacity before overwriting the oldest retained bytes.
	fill := min(len(p), stderrTailLimit-len(t.data))
	t.data = append(t.data, p[:fill]...)
	p = p[fill:]
	if len(p) == 0 {
		return n, nil
	}

	// At this point the ring is full. Record the byte immediately
	// preceding the new logical start to detect a truncated line.
	t.partial = t.data[(t.start+len(p)-1)%stderrTailLimit] != '\n'
	first := copy(t.data[t.start:], p)
	copy(t.data, p[first:])
	t.start = (t.start + len(p)) % stderrTailLimit
	t.dropped += len(p)
	return n, nil
}

// orderedBytes returns the retained suffix in stream order. A wrapped ring
// requires a copy only when read, rather than on every incoming write.
func (t *stderrTail) orderedBytes() []byte {
	if t.start == 0 {
		return t.data
	}
	out := make([]byte, len(t.data))
	n := copy(out, t.data[t.start:])
	copy(out[n:], t.data[:t.start])
	return out
}

// completeLines excludes a leading fragment only when a line was cut.
func (t *stderrTail) completeLines() []byte {
	data := t.orderedBytes()
	if !t.partial {
		return data
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return data[i+1:]
	}
	return nil
}

func runShellCommand(shell string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	switch shell {
	case "bash", "zsh", "sh":
	default:
		fmt.Fprintln(stderr, "unsupported shell")
		return 2
	}
	if len(args) == 0 {
		return 2
	}
	cmd := exec.Command(shell, args...)
	cmd.Stdin = stdin
	cmd.Stdout = stdout
	var tail stderrTail
	fullOutput := os.Getenv("RODLOG_SHELL_FULL_OUTPUT") == "1"
	collector := &stderrDiagnostics{shell: shell}
	capture := &stderrSpool{tail: &tail, output: stderr, full: fullOutput, collector: collector}
	if file, createErr := os.CreateTemp("", "rodlog-stderr-*"); createErr == nil {
		capture.file = file
		defer os.Remove(file.Name())
		defer file.Close()
	}
	cmd.Stderr = capture
	err := cmd.Run()
	if err == nil {
		if !fullOutput && !capture.streaming {
			if capture.file != nil {
				if _, seekErr := capture.file.Seek(0, io.SeekStart); seekErr == nil {
					_, _ = io.Copy(stderr, capture.file)
					return 0
				}
			}
			if tail.dropped > 0 {
				fmt.Fprintf(stderr, "[rodlog: %d earlier stderr bytes omitted; use RODLOG_SHELL_FULL_OUTPUT=1]\n", tail.dropped)
			}
			_, _ = stderr.Write(tail.orderedBytes())
		}
		return 0
	}
	status := 126
	if exit, ok := err.(*exec.ExitError); ok {
		status = exit.ExitCode()
		if ws, ok := exit.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			status = 128 + int(ws.Signal())
		}
	} else {
		fmt.Fprintln(stderr, err)
		if _, ok := err.(*exec.Error); ok {
			status = 127
		}
	}
	collector.finishLine()
	found := collector.set.withStatus(status)
	if len(found) == 0 {
		found = append(found, fallbackShellDiagnostic(shell, tail.completeLines(), status))
	}
	if len(found) > 1 {
		fmt.Fprintf(stderr, "\n%d distinct errors detected (process exit %d)\n", len(found), status)
	}
	for index, item := range found {
		if item.Code == "SH_UNKNOWN_SUBCOMMAND" {
			if suggestion := subcommandCorrection(args, item.Message); suggestion != "" {
				item.Suggestion = suggestion
			}
		}
		if item.Code == "SH_UNKNOWN_OPTION" {
			if suggestion := completionCorrection(args, item.Message); suggestion != "" {
				item.Suggestion = suggestion
			}
		}
		var choices []CommandChoice
		if item.Code == "SH_UNKNOWN_SUBCOMMAND" {
			choices = subcommandChoices(args, item.Message)
		}
		output := ""
		if index == len(found)-1 && !fullOutput && !capture.streaming && len(tail.data) > 0 {
			output = compactShellOutput(string(tail.completeLines()))
			if tail.dropped > 0 {
				output = fmt.Sprintf("… %d earlier stderr bytes omitted\n%s", tail.dropped, output)
			}
		}
		fmt.Fprintln(stderr, renderShellDiagnostic(item, stderr, inlineShellSource(args), shellDiagnosticSections(stderr, choices, output)))
	}
	return status
}

// fallbackShellDiagnostic is only needed when the stream yielded no recognized errors.
func fallbackShellDiagnostic(shell string, tail []byte, status int) diagnostics.Diagnostic {
	lines := strings.Split(strings.TrimSpace(string(tail)), "\n")
	d := diagnostics.Analyze(shell, lines[len(lines)-1], status)
	for i := len(lines) - 1; i >= 0; i-- {
		candidate := diagnostics.Analyze(shell, lines[i], status)
		if candidate.Code != "SH_UNKNOWN" && candidate.Code != "SH_SILENT_FAILURE" {
			d = candidate
			break
		}
	}
	// Prefer the actual option error over subsequent usage descriptions.
	for _, line := range lines {
		candidate := diagnostics.Analyze(shell, line, status)
		if candidate.Code == "SH_UNKNOWN_OPTION" {
			d = candidate
			break
		}
	}
	return d
}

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

// stderrSpool bounds disk usage and switches to streaming on overflow.
// Capture failures must not change the child process exit status.
type stderrSpool struct {
	collector *stderrDiagnostics
	tail      *stderrTail
	file      *os.File
	output    io.Writer
	full      bool
	streaming bool
	size      int64
}

const stderrSpoolLimit = 16 * 1024 * 1024

func (s *stderrSpool) Write(p []byte) (int, error) {
	originalLen := len(p)
	if s.collector != nil {
		s.collector.write(p)
	}
	_, _ = s.tail.Write(p)
	if s.full || s.streaming {
		_, _ = s.output.Write(p)
	}
	if s.streaming || s.file == nil {
		return len(p), nil
	}
	if s.size+int64(len(p)) <= stderrSpoolLimit {
		n, err := s.file.Write(p)
		s.size += int64(n)
		if err == nil && n == len(p) {
			return len(p), nil
		}
		// Replay only the bytes already stored, then forward the remainder.
		p = p[n:]
	}
	if !s.full {
		if _, err := s.file.Seek(0, io.SeekStart); err == nil {
			_, _ = io.Copy(s.output, s.file)
		}
		_, _ = s.output.Write(p)
	}
	s.streaming = true
	return originalLen, nil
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
