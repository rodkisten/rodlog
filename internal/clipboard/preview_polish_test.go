package clipboard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPreviewPolishPreservesPayload(t *testing.T) {
	data := []byte("\n\nFIRST\nSECOND\nTHIRD\n")
	original := bytes.Clone(data)

	for _, width := range []int{
		20, 36, 58, 80, 120,
	} {
		got := RenderPreview(
			data,
			width,
			240,
			5,
		)

		if !strings.Contains(
			ansi.Strip(got),
			"FIRST",
		) {
			t.Fatal("missing preview content")
		}

		for _, row := range strings.Split(
			got,
			"\n",
		) {
			if ansi.StringWidth(row) >= width {
				t.Fatalf(
					"width exceeded: %d",
					width,
				)
			}
		}
	}

	if !bytes.Equal(data, original) {
		t.Fatal("preview changed original payload")
	}
}

func TestPreviewPolishCompactHeader(t *testing.T) {
	got := ansi.Strip(
		RenderPreview(
			[]byte("\n\nFIRST\nSECOND"),
			58,
			240,
			5,
		),
	)

	rows := strings.Split(got, "\n")

	separator := -1
	first := -1

	for i, row := range rows {
		if separator < 0 &&
			strings.Contains(row, "\u00B7") {
			separator = i
		}

		if strings.Contains(row, "FIRST") {
			first = i
			break
		}
	}

	if separator < 0 || first != separator+1 {
		t.Fatalf(
			"unexpected header spacing: %q",
			got,
		)
	}
}
