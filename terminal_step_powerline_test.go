package rodlog

import (
	"strings"
	"testing"
	"time"
)

func TestSemanticStepExit(t *testing.T) {
	for _, tc := range []struct {
		input string
		code  int
		known bool
	}{
		{"EXIT CODE: 0", 0, true},
		{"EXIT CODE: 7", 7, true},
		{"EXIT: 255", 255, true},
		{"EXIT: 256", 0, false},
		{"normal output", 0, false},
	} {
		code, known := semanticStepExit(tc.input)

		if known != tc.known ||
			(known && code != tc.code) {
			t.Fatalf(
				"%q: got %d/%v",
				tc.input, code, known,
			)
		}
	}
}

func TestExplicitStepTool(t *testing.T) {
	if explicitStepTool("SMOKE TEST", "VITEST") {
		t.Fatal("Generic test incorrectly classified")
	}

	if explicitStepTool("FORMAT", "OXFMT") {
		t.Fatal("Generic format incorrectly classified")
	}

	if !explicitStepTool("PNPM DEPENDENCIES", "PNPM") {
		t.Fatal("Explicit tool was not preserved")
	}
}

func TestSemanticStepPowerline(t *testing.T) {
	for _, tc := range []struct {
		code     int
		known    bool
		expected string
	}{
		{0, true, "\u2713 0"},
		{7, true, "\u2715 7"},
		{0, false, "\u2014"},
	} {
		got := semanticStepResult(
			"BUILD",
			3*time.Second,
			tc.code,
			tc.known,
			58,
		)

		for _, expected := range []string{
			"BUILD", "3.0s", "\ue0b0", "\ue0b4", tc.expected,
		} {
			if !strings.Contains(got, expected) {
				t.Fatalf("Missing %q in %q", expected, got)
			}
		}
	}
}
