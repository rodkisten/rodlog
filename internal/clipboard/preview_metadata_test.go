package clipboard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPreviewMetadataNumberFormat(t *testing.T) {
	cases := map[int]string{
		0:        "0",
		80:       "80",
		999:      "999",
		1000:     "1.000",
		50000:    "50.000",
		1048576:  "1.048.576",
		10000000: "10.000.000",
	}

	for input, expected := range cases {
		if got := formatCharacterCount(input); got != expected {
			t.Fatalf(
				"input=%d got=%q expected=%q",
				input,
				got,
				expected,
			)
		}
	}
}

func TestPreviewMetadataWide(t *testing.T) {
	rows := layoutPreviewMetadata(
		[]string{
			"Copy: 50.000 characters",
			"Entire output",
		},
		53,
	)

	if len(rows) != 1 {
		t.Fatalf("expected one row: %q", rows)
	}

	if ansi.StringWidth(rows[0]) != 53 {
		t.Fatal("incorrect metadata width")
	}

	if !strings.HasSuffix(
		rows[0],
		"Entire output",
	) {
		t.Fatal("missing right-aligned status")
	}
}

func TestPreviewMetadataNarrow(t *testing.T) {
	for _, width := range []int{
		7, 12, 20, 32,
	} {
		rows := layoutPreviewMetadata(
			[]string{
				"Copy: 50.000 characters",
				"Entire output",
			},
			width,
		)

		if len(rows) < 2 {
			t.Fatal("expected stacked metadata")
		}

		for _, row := range rows {
			if ansi.StringWidth(row) > width {
				t.Fatalf(
					"metadata overflow: %q",
					row,
				)
			}
		}
	}
}

func TestPreviewMetadataSeparateCounters(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 82451)

	payload, err := PreparePayload(
		data,
		PayloadPolicy{
			MaxChars: 50000,
			MaxBytes: DefaultOSCMaxBytes,
			Footer:   true,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	original := bytes.Clone(payload.Data)

	got := ansi.Strip(
		RenderPreviewWithMetadata(
			payload.Data,
			58,
			240,
			5,
			payload.PreviewMetadata(),
		),
	)

	for _, expected := range []string{
		"Copy: 50.000 characters",
		"Truncated",
		"Omitted: " +
			formatCharacterCount(payload.Remaining),
		"preview",
		"Use --entire",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing %q", expected)
		}
	}

	if !bytes.Equal(original, payload.Data) {
		t.Fatal("metadata modified payload")
	}
}
