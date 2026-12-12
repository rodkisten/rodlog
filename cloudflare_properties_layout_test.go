package rodlog

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflarePropertiesCompactLayout(t *testing.T) {
	properties, ok := parseCloudflareProperties(
		`{ reason: 'success', bytes: 39987, type: 'image/avif' }`,
	)

	if !ok {
		t.Fatal("invalid fixture")
	}

	got := ansi.Strip(renderCloudflareProperties(
		properties,
		Options{
			Color:         true,
			Detail:        DetailCompact,
			ViewportWidth: 80,
		},
	))

	if strings.Count(strings.TrimSpace(got), "\n") != 0 {
		t.Fatalf("expected one compact line: %q", got)
	}

	for _, expected := range []string{
		"success", "39.05 KiB", "AVIF",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %q", expected, got)
		}
	}
}

func TestCloudflarePropertiesMobileLayout(t *testing.T) {
	properties, ok := parseCloudflareProperties(
		`{ reason: 'success', host: 'cloudinary.com', bytes: 39987, type: 'image/avif', processed: 50 }`,
	)

	if !ok {
		t.Fatal("invalid fixture")
	}

	got := renderCloudflareProperties(
		properties,
		Options{
			Color:         true,
			Detail:        DetailCompact,
			ViewportWidth: 32,
		},
	)

	for _, line := range strings.Split(
		strings.TrimRight(got, "\n"), "\n",
	) {
		if ansi.StringWidth(line) > 32 {
			t.Fatalf("viewport overflow: %q", line)
		}
	}

	visible := ansi.Strip(got)

	for _, expected := range []string{
		"success",
		"cloudinary.com",
		"39.05 KiB",
		"AVIF",
		"50 processed",
	} {
		if !strings.Contains(visible, expected) {
			t.Fatalf("missing %q: %q", expected, visible)
		}
	}
}

func TestCloudflarePropertiesUnknownFields(t *testing.T) {
	properties, ok := parseCloudflareProperties(
		`{ customField: 'custom value', enabled: true }`,
	)

	if !ok {
		t.Fatal("invalid fixture")
	}

	got := ansi.Strip(renderCloudflareProperties(
		properties,
		Options{ViewportWidth: 80},
	))

	for _, expected := range []string{
		"customField: custom value",
		"enabled: true",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("unknown field lost: %q", got)
		}
	}
}
