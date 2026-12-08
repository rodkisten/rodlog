package rodlog

import (
	"strings"
	"testing"
)

func TestDiagnosticMessageIntegrity(t *testing.T) {
	message := "No overload matches this call. " + strings.Repeat("parameter signature ", 12)
	for _, detail := range []DiagnosticDetail{DetailCompact, DetailVerbose} {
		lines, hidden := diagnosticMessageLines(&Diagnostic{Tool: TypeScript, Code: "TS2769"}, message, detail)
		if hidden != 0 || len(lines) != 1 || lines[0] != message {
			t.Fatalf("message lost: %q, hidden=%d", lines, hidden)
		}
	}
}
