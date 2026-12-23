package clipboard

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWaitEnter(t *testing.T) {
	model := newWaitModel(2418)

	result, cmd := model.Update(
		tea.KeyMsg{Type: tea.KeyEnter},
	)

	got := result.(waitModel)

	if !got.done ||
		got.decision != WaitConfirmed ||
		cmd == nil {
		t.Fatal("Enter must confirm and quit")
	}

	if got.View() != "" {
		t.Fatal("finished view must be empty")
	}
}

func TestWaitCancellation(t *testing.T) {
	keys := []tea.KeyMsg{
		{Type: tea.KeyEsc},
		{Type: tea.KeyCtrlC},
		{Type: tea.KeyCtrlD},
		{Type: tea.KeyTab},
		{Type: tea.KeySpace},
		{
			Type:  tea.KeyRunes,
			Runes: []rune{'x'},
		},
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
	view := newWaitModel(2418).View()

	for _, expected := range []string{
		"Waiting for confirmation",
		"2418 bytes ready",
		"Enter to copy",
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
		output.String(),
		"Copy cancelled",
	) {
		t.Fatal("missing cancellation feedback")
	}

	output.Reset()

	WriteFeedback(&output, true, 2418)

	if !strings.Contains(
		output.String(),
		"2418 bytes sent",
	) {
		t.Fatal("missing copy feedback")
	}
}
