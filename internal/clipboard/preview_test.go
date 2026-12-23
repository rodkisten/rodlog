package clipboard

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestClipboardPreview(t *testing.T) {
	cases := []struct {
		name  string
		input string
		limit int
		want  string
	}{
		{
			"plain",
			"hello world",
			80,
			"hello world",
		},
		{
			"ansi",
			"\x1b[31mhello\x1b[0m",
			80,
			"hello",
		},
		{
			"multiline",
			"hello\n\nworld\r\nnext\tline",
			80,
			"hello world next line",
		},
		{
			"control",
			"a\x00b\x07c",
			80,
			"abc",
		},
		{
			"disabled",
			"hello",
			0,
			"",
		},
		{
			"truncate",
			"hello world",
			5,
			"hell\u2026",
		},
		{
			"invalid UTF8",
			"a\xffb",
			80,
			"ab",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Preview(
				[]byte(tc.input),
				tc.limit,
			)

			if got != tc.want {
				t.Fatalf(
					"got %q want %q",
					got,
					tc.want,
				)
			}

			if strings.ContainsAny(
				got,
				"\n\r\x1b",
			) {
				t.Fatal("unsafe preview")
			}
		})
	}
}

func TestClipboardPreviewUnicode(t *testing.T) {
	got := Preview(
		[]byte("\u4F60\u597D\u4E16\u754C"),
		5,
	)

	if ansi.StringWidth(got) > 5 {
		t.Fatal("preview exceeds display width")
	}
}

func TestClipboardPreviewLimit(t *testing.T) {
	cases := map[string]int{
		"":        DefaultPreviewLimit,
		"40":      40,
		"0":       0,
		"-1":      DefaultPreviewLimit,
		"invalid": DefaultPreviewLimit,
		"999999":  DefaultPreviewLimit,
	}

	for value, expected := range cases {
		t.Setenv(
			"RODLOG_CLIPBOARD_PREVIEW_LIMIT",
			value,
		)

		if got := PreviewLimit(); got != expected {
			t.Fatalf(
				"%q: got %d want %d",
				value,
				got,
				expected,
			)
		}
	}
}

func TestClipboardCopiedPreview(t *testing.T) {
	var output strings.Builder

	WriteCopied(
		&output,
		[]byte("hello\nworld"),
		80,
	)

	plain := ansi.Strip(output.String())

	if !strings.HasPrefix(plain, "\n") {
		t.Fatal("missing top spacing")
	}

	if !strings.Contains(
		plain,
		"hello world",
	) {
		t.Fatal("missing preview")
	}

	output.Reset()

	WriteCopied(
		&output,
		[]byte("private payload"),
		0,
	)

	if strings.Contains(
		output.String(),
		"private payload",
	) {
		t.Fatal("disabled preview leaked payload")
	}
}
