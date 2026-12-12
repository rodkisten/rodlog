package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSemanticJSONMetadata(t *testing.T) {
	got, ok := renderCloudflareConsole(
		"info",
		`{
			"event":"asr.completed",
			"engine":"faster-whisper",
			"model":"small",
			"language":"pt",
			"durationMs":2996,
			"segments":3,
			"id":9007199254740993,
			"custom":{"value":42}
		}`,
		Options{
			Color:         true,
			Detail:        DetailCompact,
			ViewportWidth: 80,
		},
	)

	if !ok {
		t.Fatal("structured JSON rejected")
	}

	got = ansi.Strip(got)

	for _, expected := range []string{
		"asr.completed",
		"faster-whisper",
		"small",
		"PT",
		"2.996 s",
		"3 segments",
		"9007199254740993",
		`custom: {"value":42}`,
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %q", expected, got)
		}
	}
}

func TestSemanticDuration(t *testing.T) {
	cases := map[string]string{
		"812":     "812 ms",
		"1250":    "1.25 s",
		"2996":    "2.996 s",
		"120000":  "2.00 min",
		"invalid": "invalid",
		"-1":      "-1",
	}

	for input, expected := range cases {
		if got := semanticMilliseconds(input); got != expected {
			t.Fatalf("%s: got %q, want %q",
				input, got, expected)
		}
	}
}
