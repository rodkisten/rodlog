package clipboard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPreviewCardResponsive(t *testing.T) {
	data := []byte(
		"FIRST LINE\n" +
			"SECOND LINE\n" +
			"THIRD LINE\n" +
			"FOURTH LINE\n" +
			"FIFTH LINE\n" +
			strings.Repeat("x", 500),
	)

	original := bytes.Clone(data)

	for _, width := range []int{
		8, 12, 20, 24, 36, 58, 80, 120,
	} {
		got := RenderPreviewWithMetadata(
			data,
			width,
			80,
			5,
			[]string{
				"Copy: 50000 characters",
				"Omitted: 123456 characters",
			},
		)

		for _, row := range strings.Split(
			got,
			"\n",
		) {
			if ansi.StringWidth(row) >= width {
				t.Fatalf(
					"width %d exceeded: %q",
					width,
					ansi.Strip(row),
				)
			}
		}
	}

	if !bytes.Equal(data, original) {
		t.Fatal("card modified payload")
	}
}

func TestPreviewCardMetadata(t *testing.T) {
	payload, err := PreparePayload(
		bytes.Repeat([]byte("x"), 1000),
		PayloadPolicy{
			MaxChars: 100,
			MaxBytes: 1000,
			Footer:   true,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	got := ansi.Strip(
		RenderPreviewWithMetadata(
			payload.Data,
			58,
			80,
			5,
			payload.PreviewMetadata(),
		),
	)

	for _, expected := range []string{
		"Output preview",
		"Copy: 100 characters",
		"Omitted:",
		"Use --entire for full output",
		"caracteres restantes",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q", expected)
		}
	}
}

func TestPreviewCardDisabled(t *testing.T) {
	got := RenderPreviewWithMetadata(
		[]byte("private output"),
		58,
		80,
		0,
		[]string{"metadata"},
	)

	if got != "" {
		t.Fatal("disabled preview rendered content")
	}
}
