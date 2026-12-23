package clipboard

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestMultilinePreviewDefault(t *testing.T) {
	t.Setenv("RODLOG_CLIPBOARD_PREVIEW_LINES", "")

	if PreviewLines() != 5 {
		t.Fatal("expected five default lines")
	}
}

func TestMultilinePreviewPreservesLines(t *testing.T) {
	data := []byte("one\r\n\r\ntwo\nthree\nfour\nfive\n")

	got := MultilinePreview(data, 58, 5)
	want := "one\n\ntwo\nthree\nfour\u2026"

	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}

	if strings.Count(got, "\n") != 4 {
		t.Fatal("expected five visual rows")
	}
}

func TestMultilinePreviewSanitization(t *testing.T) {
	data := []byte(
		"\x1b[31mhello\x1b[0m\n" +
			"\x00world\x07\n" +
			"\u202Etext",
	)

	got := MultilinePreview(data, 58, 5)

	if got != "hello\nworld\ntext" {
		t.Fatalf("unsafe preview: %q", got)
	}
}

func TestMultilinePreviewWidth(t *testing.T) {
	data := []byte(
		"\u4F60\u597D\u4E16\u754C\n" +
			"abcdefghijklmnopqrstuvwxyz",
	)

	for width := 1; width <= 58; width++ {
		got := MultilinePreview(data, width, 5)

		for _, row := range strings.Split(got, "\n") {
			if ansi.StringWidth(row) > width {
				t.Fatalf(
					"row exceeds width %d: %q",
					width,
					row,
				)
			}
		}
	}
}

func TestMultilinePreviewDoesNotModifyPayload(t *testing.T) {
	data := []byte("one\n\x1b[31mtwo\x1b[0m\n")
	original := bytes.Clone(data)

	_ = MultilinePreview(data, 5, 1)
	_ = RenderPreview(data, 58, 80, 5)

	if !bytes.Equal(data, original) {
		t.Fatal("preview modified payload")
	}
}

func TestMultilinePreviewLayout(t *testing.T) {
	got := ansi.Strip(
		RenderPreview(
			[]byte("one\ntwo"),
			58,
			80,
			5,
		),
	)

	for _, expected := range []string{
		"Output preview",
		"\u256D",
		"\u256F",
		"\u00B7",
		"one",
		"two",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf(
				"missing %q in card: %q",
				expected,
				got,
			)
		}
	}

	for _, row := range strings.Split(got, "\n") {
		if row == "" {
			continue
		}

		if ansi.StringWidth(row) != 57 {
			t.Fatalf(
				"unexpected card width: %q",
				row,
			)
		}
	}
}

func TestMultilinePreviewBeforeConfirmation(t *testing.T) {
	model := newWaitModel(13)

	model.width = 58
	model.previewData = []byte("first\nsecond")
	model.previewLimit = 80
	model.previewLines = 5

	got := ansi.Strip(model.View().Content)

	preview := strings.Index(got, "first")
	second := strings.Index(got, "second")

	if preview < 0 || second <= preview {
		t.Fatalf("missing preview rows: %q", got)
	}
	confirmation := strings.Index(got, "Enter to copy")

	if preview < 0 ||
		confirmation < 0 ||
		preview >= confirmation {
		t.Fatalf("unexpected waiting view: %q", got)
	}
}

func TestMultilinePreviewFinalResult(t *testing.T) {
	var output strings.Builder

	WritePreviewResult(
		&output,
		PillSuccess,
		[]byte("first\nsecond"),
		80,
		5,
	)

	got := ansi.Strip(output.String())

	preview := strings.Index(got, "first")
	second := strings.Index(got, "second")

	if preview < 0 || second <= preview {
		t.Fatalf("missing preview rows: %q", got)
	}
	status := strings.Index(got, "Copied")

	if preview < 0 || status <= preview {
		t.Fatalf("unexpected result: %q", got)
	}
}

func TestMultilinePreviewDisabled(t *testing.T) {
	for _, tc := range [][2]int{
		{0, 5},
		{80, 0},
	} {
		got := RenderPreview(
			[]byte("private payload"),
			58,
			tc[0],
			tc[1],
		)

		if got != "" {
			t.Fatal("disabled preview leaked content")
		}
	}
}
