package main

import (
	"strings"

	"github.com/rodkisten/rodlog/diagnostics"
)

func collectShellDiagnostics(shell string, lines []string, status int) []diagnostics.Diagnostic {
	type key struct {
		file, code, message string
		line                int
	}
	seen := make(map[key]bool)
	var result []diagnostics.Diagnostic
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		// Classify line evidence independently of process-wide exit fallbacks.
		d := diagnostics.Analyze(shell, line, 0)
		d.ExitCode = status
		if d.Code == "SH_UNKNOWN" || d.Code == "SH_SILENT_FAILURE" || d.Code == "SH_SIGKILL_POSSIBLE" {
			continue
		}
		k := key{d.File, d.Code, d.Message, d.Line}
		if seen[k] {
			continue
		}
		seen[k] = true
		result = append(result, d)
		if len(result) == 32 {
			break
		}
	}
	return result
}
