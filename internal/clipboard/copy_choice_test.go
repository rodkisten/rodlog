package clipboard

import (
	"bytes"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCopyChoiceKeys(t *testing.T) {
	cases := []struct {
		key       rune
		available bool
		done      bool
		decision  WaitDecision
	}{
		{'a', true, true, WaitConfirmedEntire},
		{'A', true, true, WaitConfirmedEntire},
		{'a', false, false, WaitCancelled},
		{'x', true, true, WaitCancelled},
	}

	for _, tc := range cases {
		model := newWaitModel(100)
		model.canCopyAll = tc.available

		next, _ := model.Update(
			tea.KeyPressMsg{
				Code: tc.key,
				Text: string(tc.key),
			},
		)

		got := next.(waitModel)

		if got.done != tc.done ||
			got.decision != tc.decision {
			t.Fatalf(
				"unexpected decision for %q: %+v",
				tc.key,
				got,
			)
		}
	}
}

func TestCopyChoiceResponsiveHint(t *testing.T) {
	for _, width := range []int{
		8, 12, 20, 24, 36, 58, 80, 120,
	} {
		got := renderCopyChoiceHint(width)

		for _, row := range strings.Split(got, "\n") {
			if ansi.StringWidth(row) > width {
				t.Fatalf(
					"hint overflow at %d: %q",
					width,
					row,
				)
			}
		}
	}

	got := ansi.Strip(renderCopyChoiceHint(58))

	for _, expected := range []string{
		"Enter", "Copy all", "Esc",
	} {
		if !strings.Contains(got, expected) {
			t.Fatalf("missing hint: %q", expected)
		}
	}
}

func TestCopyChoiceConditionalHint(t *testing.T) {
	model := newWaitModel(100)
	model.width = 58

	got := ansi.Strip(model.View().Content)

	if strings.Contains(got, "Copy all") {
		t.Fatal("unavailable shortcut advertised")
	}

	model.canCopyAll = true

	got = ansi.Strip(model.View().Content)

	if !strings.Contains(got, "Copy all") {
		t.Fatal("available shortcut missing")
	}
}

func TestCopyChoiceOriginalPayload(t *testing.T) {
	original := bytes.Repeat(
		[]byte("original output\n"),
		10000,
	)

	policy := PayloadPolicy{
		MaxChars: 50000,
		MaxBytes: DefaultOSCMaxBytes,
		Footer:   true,
	}

	prepared, err := PreparePayload(original, policy)

	if err != nil || !prepared.Truncated {
		t.Fatal("expected truncated payload")
	}

	policy.Entire = true

	full, err := PreparePayload(original, policy)

	if err != nil ||
		full.Truncated ||
		!bytes.Equal(full.Data, original) {
		t.Fatal("original payload not preserved")
	}

	policy.MaxBytes = 100

	if _, err := PreparePayload(
		original,
		policy,
	); err == nil {
		t.Fatal("transport limit bypassed")
	}
}
