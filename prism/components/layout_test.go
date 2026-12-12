package components

import (
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestMetricGridResponsive(t *testing.T) {
	metrics := []Metric{
		{Label: "Requests", Value: "128"},
		{Label: "Latency", Value: "82", Unit: "ms"},
		{Label: "Errors", Value: "2"},
		{Label: "Success", Value: "98.4%"},
	}

	for _, width := range []int{24, 32, 48, 64, 100} {
		got := MetricGrid(metrics, Theme{}, width)

		if lipgloss.Width(got) > width {
			t.Fatalf("overflow at %d: %q", width, got)
		}

		for _, metric := range metrics {
			if !strings.Contains(got, metric.Value) {
				t.Fatalf("metric lost at %d: %s", width, got)
			}
		}
	}
}

func TestCardWidth(t *testing.T) {
	for _, width := range []int{24, 32, 48, 80} {
		got := Card("Prism", Theme{}, width)

		if lipgloss.Width(got) != width {
			t.Fatalf("card width %d: %q", width, got)
		}
	}
}

func TestSparkline(t *testing.T) {
	got := Sparkline(
		[]float64{0, 1, 2, 3, 4, 5, 6, 7},
		Theme{},
	)

	if got != "▁▂▃▄▅▆▇█" {
		t.Fatal(got)
	}
}

func TestSparklineMissingSample(t *testing.T) {
	got := Sparkline(
		[]float64{1, math.NaN(), 3},
		Theme{},
	)

	if got != "▁ █" {
		t.Fatal(got)
	}
}

func TestStatus(t *testing.T) {
	got := (Status{
		Kind:  StatusError,
		Label: "Timeout",
	}).Render(Theme{})

	if got != "× Timeout" {
		t.Fatal(got)
	}
}
