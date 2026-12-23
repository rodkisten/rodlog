package clipboard

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func TestPreviewBudgetTotalLimit(t *testing.T) {
	data := []byte("abc\ndef\nghi\njkl")

	got := BuildPreview(data, 58, 5, 7)

	if got.Text != "abc\ndef" {
		t.Fatalf("unexpected preview: %q", got.Text)
	}

	if got.Total != 15 ||
		got.Displayed != 7 ||
		got.Remaining != 8 {
		t.Fatalf("unexpected counts: %+v", got)
	}
}

func TestPreviewBudgetLineLimit(t *testing.T) {
	data := []byte("a\nb\nc\nd\ne\nf")

	got := BuildPreview(data, 58, 5, 80)

	if got.Text != "a\nb\nc\nd\ne" {
		t.Fatalf("unexpected rows: %q", got.Text)
	}

	if got.Remaining != 2 {
		t.Fatalf("unexpected remaining: %+v", got)
	}
}

func TestPreviewBudgetUnicode(t *testing.T) {
	data := []byte(
		"\u00E1\u00E9\u00ED\u00F3\u00FA",
	)

	got := BuildPreview(data, 58, 5, 3)

	if got.Total != 5 ||
		got.Displayed != 3 ||
		got.Remaining != 2 {
		t.Fatalf("unicode counts: %+v", got)
	}

	if !utf8.ValidString(got.Text) {
		t.Fatal("invalid UTF-8 preview")
	}
}

func TestPreviewBudgetWideCharacters(t *testing.T) {
	data := []byte(
		"\u4F60\u597D\u4E16\u754C",
	)

	got := BuildPreview(data, 4, 5, 80)

	if ansi.StringWidth(got.Text) > 4 {
		t.Fatal("preview exceeds terminal width")
	}

	if got.Displayed != 2 ||
		got.Remaining != 2 {
		t.Fatalf("unexpected counts: %+v", got)
	}
}

func TestPreviewBudgetSanitization(t *testing.T) {
	data := []byte(
		"\x1b[31mabc\x1b[0m\r\n" +
			"\x00def",
	)

	got := BuildPreview(data, 58, 5, 80)

	if got.Text != "abc\ndef" ||
		got.Total != 7 ||
		got.Remaining != 0 {
		t.Fatalf("unexpected preview: %+v", got)
	}
}

func TestPreviewBudgetLongRows(t *testing.T) {
	data := []byte(
		"abcdefghij\nsecond\nthird",
	)

	got := BuildPreview(data, 4, 5, 80)

	if got.Text != "abcd\nseco\nthir" {
		t.Fatalf("unexpected preview: %q", got.Text)
	}

	if got.Remaining != 9 {
		t.Fatalf("unexpected counts: %+v", got)
	}
}

func TestPreviewBudgetFooter(t *testing.T) {
	got := ansi.Strip(
		RenderPreview(
			[]byte("abcdefghij"),
			58,
			5,
			5,
		),
	)

	if !strings.Contains(
		got,
		"(mais 5 caracteres restantes)",
	) {
		t.Fatalf("missing footer: %q", got)
	}
}

func TestPreviewBudgetNoFooterWhenComplete(t *testing.T) {
	got := ansi.Strip(
		RenderPreview(
			[]byte("complete"),
			58,
			80,
			5,
		),
	)

	if strings.Contains(got, "restantes") {
		t.Fatal("unexpected overflow footer")
	}
}

func TestPreviewBudgetPreservesPayload(t *testing.T) {
	data := bytes.Repeat(
		[]byte("payload\n"),
		1024,
	)

	original := bytes.Clone(data)

	got := BuildPreview(data, 58, 5, 10)

	if got.Displayed > 10 {
		t.Fatal("visual budget exceeded")
	}

	if got.Total != got.Displayed+got.Remaining {
		t.Fatal("invalid character accounting")
	}

	if !bytes.Equal(data, original) {
		t.Fatal("clipboard payload changed")
	}
}

func TestPreviewBudgetDisabled(t *testing.T) {
	for _, limits := range [][3]int{
		{0, 5, 80},
		{58, 0, 80},
		{58, 5, 0},
	} {
		got := BuildPreview(
			[]byte("private"),
			limits[0],
			limits[1],
			limits[2],
		)

		if got != (PreviewBudget{}) {
			t.Fatal("disabled preview leaked content")
		}
	}
}

func TestPreviewBudgetCache(t *testing.T) {
	model := newWaitModel(100)

	model.width = 58
	model.previewData = []byte("abcdefghij")
	model.previewLimit = 5
	model.previewLines = 5

	model.refreshPreview()

	if !model.previewCached ||
		model.previewCache == "" {
		t.Fatal("preview was not cached")
	}

	first := model.previewCache

	model.width = 20
	model.refreshPreview()

	if model.previewCache == first {
		t.Fatal("resize did not refresh preview")
	}
}
