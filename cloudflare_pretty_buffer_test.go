package rodlog

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestCloudflarePrettyNestedDelimiters(t *testing.T) {
	cases := []struct {
		input   string
		pending bool
	}{
		{"{", true},
		{"{ reason: 'success' }", false},
		{"{ nested: { items: [1, 2] } }", false},
		{"{ message: '}'", true},
		{"{ message: '}' }", false},
		{"{ items: [1, 2", true},
		{"{ message: 'it\\'s ready' }", false},
	}

	for _, tc := range cases {
		if got := cloudflareObjectPending(tc.input); got != tc.pending {
			t.Fatalf("unexpected balance for %q: %v", tc.input, got)
		}
	}
}

func TestCloudflarePrettyMultilineStream(t *testing.T) {
	input := "(info) preview.image {\n" +
		"  reason: 'success',\n" +
		"  host: 'cloudinary.com',\n" +
		"  bytes: 39987,\n" +
		"  type: 'image/avif'\n" +
		"}\n" +
		"(warn) rustrak.delivery_failed\n" +
		"GET https://example.com/health - Ok @ now\n"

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
		"preview.image",
		"✓",
		"cloudinary.com",
		"39.05 KiB",
		"AVIF",
		"rustrak.delivery_failed",
		"/health",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q: %q", expected, got)
		}
	}

	first := strings.Index(got, "preview.image")
	warning := strings.Index(got, "rustrak.delivery_failed")
	request := strings.Index(got, "/health")

	if first >= warning || warning >= request {
		t.Fatalf("incorrect event order: %q", got)
	}
}

func TestCloudflarePrettyIncompletePreservation(t *testing.T) {
	input := "(info) preview.image {\n" +
		"  reason: 'success',\n"

	var out bytes.Buffer

	engine := New(Options{
		Tool:   Wrangler,
		Mode:   Transform,
		Detail: DetailCompact,
		Color:  true,
	})

	if err := engine.Process(
		context.Background(),
		strings.NewReader(input),
		&out,
	); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), input) {
		t.Fatalf("incomplete record lost: %q", out.String())
	}
}
