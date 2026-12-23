package clipboard

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestWaitEnter(t *testing.T) {
	model := newWaitModel(2418)

	result, cmd := model.Update(
		tea.KeyPressMsg{
			Code: tea.KeyEnter,
		},
	)

	got := result.(waitModel)

	if !got.done ||
		got.decision != WaitConfirmed ||
		cmd == nil {
		t.Fatal("Enter must confirm and quit")
	}

	if got.View().Content != "" {
		t.Fatal("finished view must be empty")
	}
}

func TestWaitCancellation(t *testing.T) {
	keys := []tea.KeyPressMsg{
		{Code: tea.KeyEscape},
		{Code: tea.KeyTab},
		{Code: 'c', Mod: tea.ModCtrl},
		{Code: 'd', Mod: tea.ModCtrl},
		{Code: ' ', Text: " "},
		{Code: 'x', Text: "x"},
	}

	for _, key := range keys {
		result, cmd := newWaitModel(10).
			Update(key)

		got := result.(waitModel)

		if !got.done ||
			got.decision != WaitCancelled ||
			cmd == nil {
			t.Fatalf(
				"key %v must cancel and quit",
				key,
			)
		}
	}
}

func TestWaitView(t *testing.T) {
	view := ansi.Strip(
		newWaitModel(2418).View().Content,
	)

	for _, expected := range []string{
		"Clipboard",
		"Enter to copy",
		"2.4 KiB",
		"Any other key cancels",
	} {
		if !strings.Contains(view, expected) {
			t.Fatalf("missing %q", expected)
		}
	}
}

func TestWaitFeedback(t *testing.T) {
	var output strings.Builder

	WriteFeedback(&output, false, 0)

	if !strings.Contains(
		ansi.Strip(output.String()),
		"Clipboard unchanged",
	) {
		t.Fatal("missing cancellation feedback")
	}

	output.Reset()

	WriteFeedback(&output, true, 2418)

	if !strings.Contains(
		ansi.Strip(output.String()),
		"2.4 KiB",
	) {
		t.Fatal("missing copy feedback")
	}
}

func TestContextualClipboardTheme(t *testing.T) {
	t.Setenv("RODLOG_PROMPT_PROJECT", "orb")
	t.Setenv("RODLOG_PROMPT_WORKSPACE", "vinyl")
	t.Setenv("RODLOG_PROMPT_COLOR", "#805AD5")
	t.Setenv("RODLOG_PROMPT_MUTED", "#473674")

	theme := ResolveTheme()

	if theme.Project != "ORB" ||
		theme.Workspace != "VINYL" ||
		theme.Primary != "#805AD5" ||
		theme.Muted != "#473674" {
		t.Fatalf("unexpected theme: %+v", theme)
	}

	heading := ansi.Strip(theme.Heading())

	for _, label := range []string{
		"ORB",
		"VINYL",
		"CLIPBOARD",
	} {
		if !strings.Contains(heading, label) {
			t.Fatalf("missing label %q", label)
		}
	}
}

func TestClipboardThemeRejectsControlBytes(
	t *testing.T,
) {
	t.Setenv(
		"RODLOG_PROMPT_PROJECT",
		"\x1b]52;c;invalid\x07",
	)

	t.Setenv(
		"RODLOG_PROMPT_COLOR",
		"\x1b[31m",
	)

	theme := ResolveTheme()

	if theme.Project != "RODLOG" {
		t.Fatal("unsafe project label accepted")
	}

	if theme.Primary != "#64748B" {
		t.Fatal("unsafe color accepted")
	}
}

func TestClipboardSize(t *testing.T) {
	cases := map[int]string{
		0:       "0 bytes",
		1023:    "1023 bytes",
		1024:    "1.0 KiB",
		2418:    "2.4 KiB",
		1048576: "1.0 MiB",
	}

	for size, expected := range cases {
		if got := formatSize(size); got != expected {
			t.Fatalf(
				"%d: got %q expected %q",
				size,
				got,
				expected,
			)
		}
	}
}
