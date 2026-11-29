package main

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
	"syscall"

	"github.com/rodkisten/rodlog/diagnostics"
)

// stderrTail retains only a bounded suffix while the original stream is forwarded.
type stderrTail struct {
	data []byte
}

func (t *stderrTail) Write(p []byte) (int, error) {
	const limit = 64 * 1024
	if len(p) >= limit {
		t.data = append(t.data[:0], p[len(p)-limit:]...)
		return len(p), nil
	}
	if excess := len(t.data) + len(p) - limit; excess > 0 {
		copy(t.data, t.data[excess:])
		t.data = t.data[:len(t.data)-excess]
	}
	t.data = append(t.data, p...)
	return len(p), nil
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
	cmd.Stderr = io.MultiWriter(stderr, &tail)
	err := cmd.Run()
	if err == nil {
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
	lines := strings.Split(strings.TrimSpace(string(tail.data)), "\n")
	d := diagnostics.Analyze(shell, lines[len(lines)-1], status)
	for i := len(lines) - 1; i >= 0; i-- {
		candidate := diagnostics.Analyze(shell, lines[i], status)
		if candidate.Code != "SH_UNKNOWN" {
			d = candidate
			break
		}
	}
	fmt.Fprintf(stderr, "\n[rodlog] %s · %s · exit %d\n", shell, d.Code, status)
	if d.File != "" {
		fmt.Fprintf(stderr, "  Location: %q:%d\n", d.File, d.Line)
	}
	if d.Suggestion != "" {
		fmt.Fprintf(stderr, "  Help: %s\n", d.Suggestion)
	}
	return status
}
