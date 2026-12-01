package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/rodkisten/rodlog/diagnostics"
)

// stderrTail retains only a bounded suffix while the original stream is forwarded.
type stderrTail struct {
	data    []byte
	dropped int
}

func (t *stderrTail) Write(p []byte) (int, error) {
	const limit = 64 * 1024
	if len(p) >= limit {
		t.dropped += len(t.data) + len(p) - limit
		t.data = append(t.data[:0], p[len(p)-limit:]...)
		return len(p), nil
	}
	if excess := len(t.data) + len(p) - limit; excess > 0 {
		t.dropped += excess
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
	var spool *os.File
	fullOutput := os.Getenv("RODLOG_SHELL_FULL_OUTPUT") == "1"
	if fullOutput {
		cmd.Stderr = io.MultiWriter(stderr, &tail)
	} else {
		// Spool compact-mode stderr to disk so successful commands lose no output.
		cmd.Stderr = &tail
		if file, createErr := os.CreateTemp("", "rodlog-stderr-*"); createErr == nil {
			spool = file
			defer os.Remove(file.Name())
			defer file.Close()
			cmd.Stderr = io.MultiWriter(&tail, file)
		}
	}
	err := cmd.Run()
	if err == nil {
		if !fullOutput {
			if spool != nil {
				if _, seekErr := spool.Seek(0, io.SeekStart); seekErr == nil {
					_, _ = io.Copy(stderr, spool)
					return 0
				}
			}
			if tail.dropped > 0 {
				fmt.Fprintf(stderr, "[rodlog: %d earlier stderr bytes omitted; use RODLOG_SHELL_FULL_OUTPUT=1]\n", tail.dropped)
			}
			_, _ = stderr.Write(tail.data)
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
	lines := strings.Split(strings.TrimSpace(string(tail.data)), "\n")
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
	found := collectShellDiagnostics(shell, lines, status)
	if spool != nil && tail.dropped > 0 {
		if _, seekErr := spool.Seek(0, io.SeekStart); seekErr == nil {
			found = scanShellDiagnostics(shell, spool, status)
		}
	}
	if len(found) == 0 {
		found = append(found, d)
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
		if index == len(found)-1 && !fullOutput && len(tail.data) > 0 {
			output = compactShellOutput(string(tail.data))
			if tail.dropped > 0 {
				output = fmt.Sprintf("… %d earlier stderr bytes omitted\n%s", tail.dropped, output)
			}
		}
		fmt.Fprintln(stderr, renderShellDiagnostic(item, stderr, inlineShellSource(args), shellDiagnosticSections(stderr, choices, output)))
	}
	return status
}

// scanShellDiagnostics reads bounded lines from the complete stderr spool.
// Oversized lines are skipped rather than interpreted as partial diagnostics.
func scanShellDiagnostics(shell string, source io.Reader, status int) []diagnostics.Diagnostic {
	reader := bufio.NewReaderSize(source, 64*1024)
	var result []diagnostics.Diagnostic
	type key struct {
		file, code, message string
		line                int
	}
	seen := make(map[key]bool)
	for len(result) < 32 {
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
		for _, d := range collectShellDiagnostics(shell, []string{string(line)}, status) {
			k := key{d.File, d.Code, d.Message, d.Line}
			if !seen[k] {
				seen[k] = true
				result = append(result, d)
			}
		}
	}
	return result
}
