package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflarePrettyConsoleParsing(t *testing.T) {
	cases := []struct {
		input string
		level string
		event string
	}{
		{
			"(info) preview.image {",
			"info", "preview.image",
		},
		{
			"(warn) rustrak.delivery_failed",
			"warn", "rustrak.delivery_failed",
		},
		{
			"(info) spotify.scheduled_sync { processed: 50 }",
			"info", "spotify.scheduled_sync",
		},
		{
			"(error) request_failed",
			"error", "request_failed",
		},
	}

	for _, tc := range cases {
		entry, ok := parseCloudflarePrettyConsole(tc.input)

		if !ok ||
			entry.Level != tc.level ||
			entry.Event != tc.event {
			t.Fatalf("unexpected record: %+v", entry)
		}
	}
}

func TestCloudflarePrettyConsolePreservation(t *testing.T) {
	entry, ok := parseCloudflarePrettyConsole(
		"(info) preview.image { reason: 'success', bytes: 39987 }",
	)

	if !ok {
		t.Fatal("record rejected")
	}

	got := ansi.Strip(renderCloudflarePrettyConsole(
		entry,
		Options{Color: true, Detail: DetailCompact},
	))

	for _, expected := range []string{
		"preview.image", "✓", "39.05 KiB",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("field lost: %q", got)
		}
	}
}

func TestCloudflarePrettyConsoleFallback(t *testing.T) {
	for _, input := range []string{
		"ordinary terminal output",
		"GET https://example.com - Ok @ now",
		"npm warn deprecated",
	} {
		if _, ok := parseCloudflarePrettyConsole(input); ok {
			t.Fatalf("false positive: %q", input)
		}
	}
}
