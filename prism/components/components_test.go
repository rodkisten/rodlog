package components

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestMetric(t *testing.T) {
	got := (Metric{
		Label: "Duration",
		Value: "2.996",
		Unit:  "s",
	}).Render(Theme{})

	if !strings.Contains(got, "2.996 s") {
		t.Fatal(got)
	}
}

func TestKeyValueWidth(t *testing.T) {
	kv := KeyValue{
		Key:   "Engine",
		Value: "faster-whisper",
	}

	for _, width := range []int{24, 32, 48, 80} {
		got := kv.Render(Theme{}, width)

		if lipgloss.Width(got) != width {
			t.Fatalf("width %d: %q", width, got)
		}
	}
}

func TestKeyValueNarrow(t *testing.T) {
	got := (KeyValue{
		Key:   "Engine",
		Value: "faster-whisper",
	}).Render(Theme{}, 16)

	if !strings.Contains(got, "\n") {
		t.Fatal(got)
	}
}

func TestDistribution(t *testing.T) {
	segments := []Segment{
		{Count: 13},
		{Count: 1},
		{Count: 1},
	}

	for _, width := range []int{1, 16, 32, 48, 80} {
		got := Distribution(segments, width)

		if lipgloss.Width(got) != width {
			t.Fatalf("width %d: %q", width, got)
		}
	}
}

func TestEmptyDistribution(t *testing.T) {
	if got := Distribution([]Segment{{Count: 0}}, 48); got != "" {
		t.Fatal(got)
	}
}

func TestSection(t *testing.T) {
	got := Section("TRANSCRIPTION", 32, Theme{})

	if lipgloss.Width(got) != 32 {
		t.Fatal(got)
	}
}
