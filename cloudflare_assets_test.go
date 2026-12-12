package rodlog

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflareAssetsAggregation(t *testing.T) {
	input := strings.Join([]string{
		"(info) preview.image { reason: 'success', host: 'cdn.test', bytes: 1024, type: 'image/avif' }",
		"(info) preview.image { reason: 'success', host: 'cdn.test', bytes: 2048, type: 'image/avif' }",
		"(info) preview.image { reason: 'success', host: 'cdn.test', bytes: 1024, type: 'image/png' }",
		"(warn) preview.image { reason: 'missing_metadata' }",
		"(info) preview.image { reason: 'success', host: 'other.test', bytes: 512, type: 'image/webp' }",
		"",
	}, "\n")

	var out bytes.Buffer

	engine := New(Options{
		Tool:          Wrangler,
		Mode:          Transform,
		Detail:        DetailCompact,
		Color:         true,
		ViewportWidth: 64,
	})

	if err := engine.Process(
		context.Background(),
		strings.NewReader(input),
		&out,
	); err != nil {
		t.Fatal(err)
	}

	got := ansi.Strip(out.String())

	for _, expected := range []string{
		"×3",
		"2 AVIF",
		"1 PNG",
		"4.00 KiB",
		"missing metadata",
		"other.test",
		"512 B",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %q", expected, got)
		}
	}

	if strings.Index(got, "×3") >=
		strings.Index(got, "missing metadata") {
		t.Fatalf("incorrect event order: %q", got)
	}
}

func TestCloudflareAssetsEligibility(t *testing.T) {
	cases := []string{
		"(warn) preview.image { reason: 'success', host: 'cdn.test', bytes: 10, type: 'image/png' }",
		"(info) preview.image { reason: 'success', host: 'cdn.test', bytes: 10, type: 'image/png', custom: true }",
		"(info) preview.image { reason: 'success', host: 'cdn.test', bytes: -10, type: 'image/png' }",
		"(info) preview.image { reason: 'missing_metadata', host: 'cdn.test' }",
	}

	for _, input := range cases {
		entry, ok := parseCloudflarePrettyConsole(input)

		if !ok {
			t.Fatal("invalid fixture")
		}

		if _, eligible := parseCloudflareAsset(entry); eligible {
			t.Fatalf("unsafe aggregation: %q", input)
		}
	}
}
