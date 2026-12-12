package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflarePropertiesParsing(t *testing.T) {
	input := `{
		reason: 'success',
		host: 'cloudinary.com',
		bytes: 39987,
		type: 'image/avif',
		enabled: true
	}`

	properties, ok := parseCloudflareProperties(input)

	if !ok || len(properties) != 5 {
		t.Fatalf("unexpected properties: %+v", properties)
	}

	if properties[2].Value != "39987" {
		t.Fatal("byte count changed")
	}
}

func TestCloudflarePropertiesQuotedComma(t *testing.T) {
	properties, ok := parseCloudflareProperties(
		`{ message: 'hello, world', processed: 50 }`,
	)

	if !ok || len(properties) != 2 ||
		properties[0].Value != "hello, world" {
		t.Fatalf("unexpected properties: %+v", properties)
	}
}

func TestCloudflarePropertiesComplexFallback(t *testing.T) {
	for _, input := range []string{
		`{ nested: { value: 1 } }`,
		`{ items: [1, 2] }`,
		`{ invalid: }`,
	} {
		if _, ok := parseCloudflareProperties(input); ok {
			t.Fatalf("unsupported input accepted: %s", input)
		}
	}
}

func TestCloudflarePropertiesHumanBytes(t *testing.T) {
	cases := map[string]string{
		"39987":   "39.05 KiB",
		"438":     "438 B",
		"1024":    "1.00 KiB",
		"1048576": "1.00 MiB",
		"invalid": "invalid",
	}

	for input, expected := range cases {
		if got := cloudflareHumanBytes(input); got != expected {
			t.Fatalf("%s: got %q, want %q", input, got, expected)
		}
	}
}

func TestCloudflarePropertiesRendering(t *testing.T) {
	entry, ok := parseCloudflarePrettyConsole(
		"(info) preview.image { reason: 'upstream_rejected', status: 200, bytes: 39987, type: 'image/avif' }",
	)

	if !ok {
		t.Fatal("console record rejected")
	}

	got := ansi.Strip(renderCloudflarePrettyConsole(
		entry,
		Options{
			Color:  true,
			Detail: DetailCompact,
		},
	))

	for _, expected := range []string{
		"preview.image",
		"upstream rejected",
		"HTTP 200",
		"39.05 KiB",
		"AVIF",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %s", expected, got)
		}
	}
}
