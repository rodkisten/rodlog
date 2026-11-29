package main

import (
	"strings"
	"testing"

	"github.com/rodkisten/rodlog/diagnostics"
)

func TestKitchenSinkDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		message string
		code    string
	}{
		{"node: bad option: --versoin", "SH_UNKNOWN_OPTION"},
		{"bash: line 1: division by 0", "SH_DIVISION_BY_ZERO"},
		{"bash: line 1: 99: Bad file descriptor", "SH_BAD_FILE_DESCRIPTOR"},
		{"", "SH_SILENT_FAILURE"},
	} {
		if got := diagnostics.Analyze("bash", tc.message, 1).Code; got != tc.code {
			t.Errorf("%q: got %s, want %s", tc.message, got, tc.code)
		}
	}
}

func TestKitchenSinkSource(t *testing.T) {
	t.Setenv("RODLOG_SHOW_SOURCE", "1")
	source := inlineShellSource([]string{"-uc", "echo first\necho second\nmissing"})
	frame := strings.Join(shellSourceFrame(source, 3), "\n")
	if !strings.Contains(frame, "> 3 │ missing") {
		t.Fatalf("unexpected frame: %q", frame)
	}
}
