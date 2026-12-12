package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflareOutcomeClassification(t *testing.T) {
	cases := []struct {
		level   string
		reason  string
		outcome cloudflareConsoleOutcome
	}{
		{"info", "success", cloudflareOutcomeSuccess},
		{"info", "missing_metadata", cloudflareOutcomeWarning},
		{"info", "upstream_rejected", cloudflareOutcomeError},
		{"error", "success", cloudflareOutcomeError},
		{"warn", "success", cloudflareOutcomeWarning},
		{"info", "unknown", cloudflareOutcomeUnknown},
	}

	for _, tc := range cases {
		properties := []cloudflareProperty{
			{Key: "reason", Value: tc.reason},
		}

		got := classifyCloudflareConsole(tc.level, properties)

		if got != tc.outcome {
			t.Fatalf("%s/%s: unexpected outcome %v",
				tc.level, tc.reason, got)
		}
	}
}

func TestCloudflareOutcomeRendering(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			"(info) preview.image { reason: 'success', bytes: 438 }",
			[]string{"✓", "preview.image", "438 B"},
		},
		{
			"(info) preview.image { reason: 'missing_metadata' }",
			[]string{"!", "missing metadata"},
		},
		{
			"(info) preview.image { reason: 'upstream_rejected', status: 200 }",
			[]string{"×", "upstream rejected", "HTTP 200"},
		},
		{
			"(info) spotify.scheduled_sync { processed: 50 }",
			[]string{"spotify.scheduled_sync", "50 processed"},
		},
	}

	for _, tc := range cases {
		entry, ok := parseCloudflarePrettyConsole(tc.input)
		if !ok {
			t.Fatal("invalid fixture")
		}

		got := ansi.Strip(renderCloudflarePrettyConsole(
			entry,
			Options{
				Color:         true,
				Detail:        DetailCompact,
				ViewportWidth: 64,
			},
		))

		for _, expected := range tc.expected {
			if !strings.Contains(got, expected) {
				t.Fatalf("missing %q: %q", expected, got)
			}
		}
	}
}

func TestCloudflareOutcomeRedundantSuccess(t *testing.T) {
	properties := []cloudflareProperty{
		{Key: "reason", Value: "success"},
		{Key: "bytes", Value: "438"},
	}

	got := compactCloudflareProperties(
		properties,
		cloudflareOutcomeSuccess,
	)

	if len(got) != 1 || got[0].Key != "bytes" {
		t.Fatalf("unexpected compact properties: %+v", got)
	}

	if len(properties) != 2 {
		t.Fatal("original properties mutated")
	}
}
