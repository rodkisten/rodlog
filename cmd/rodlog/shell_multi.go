package main

import (
	"strings"

	"github.com/rodkisten/rodlog/diagnostics"
)

const maxShellDiagnostics = 32

// diagnosticKey identifies repeated reports without including process-wide status.
type diagnosticKey struct {
	file, code, message string
	line                int
}

// diagnosticSet preserves discovery order and bounds retained diagnostic memory.
type diagnosticSet struct {
	items []diagnostics.Diagnostic
	seen  map[diagnosticKey]struct{}
}

func (s *diagnosticSet) add(shell, line string) {
	if len(s.items) >= maxShellDiagnostics || strings.TrimSpace(line) == "" {
		return
	}
	// Classify line evidence independently of process-wide exit fallbacks.
	d := diagnostics.Analyze(shell, line, 0)
	switch d.Code {
	case "SH_UNKNOWN", "SH_SILENT_FAILURE", "SH_SIGKILL_POSSIBLE":
		return
	}
	k := diagnosticKey{d.File, d.Code, d.Message, d.Line}
	if _, exists := s.seen[k]; exists {
		return
	}
	if s.seen == nil {
		s.seen = make(map[diagnosticKey]struct{})
	}
	s.seen[k] = struct{}{}
	s.items = append(s.items, d)
}

// withStatus applies the final exit code after classification is complete.
func (s *diagnosticSet) withStatus(status int) []diagnostics.Diagnostic {
	for i := range s.items {
		s.items[i].ExitCode = status
	}
	return s.items
}

func collectShellDiagnostics(shell string, lines []string, status int) []diagnostics.Diagnostic {
	var set diagnosticSet
	for _, line := range lines {
		set.add(shell, line)
		if len(set.items) >= maxShellDiagnostics {
			break
		}
	}
	return set.withStatus(status)
}
