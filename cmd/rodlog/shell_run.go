package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/rodkisten/rodlog/diagnostics"
)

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
