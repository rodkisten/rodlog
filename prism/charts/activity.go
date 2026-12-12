package charts

import (
	"fmt"
	"strings"

	"github.com/NimbleMarkets/ntcharts/sparkline"
	"github.com/charmbracelet/x/ansi"
)

// Activity renders a bounded request series using ntcharts.
// No Bubble Tea v1 model escapes this package.
func Activity(values []int, width, height int) string {
	width = min(240, max(1, width))
	height = min(12, max(1, height))

	if len(values) == 0 {
		return "No observations"
	}

	peak := 0
	data := make([]float64, len(values))

	for i, value := range values {
		value = max(0, value)
		data[i] = float64(value)
		peak = max(peak, value)
	}

	if peak == 0 {
		return strings.Repeat("·", min(width, len(values)))
	}

	// Keep each original bucket equally represented.
	// Braille provides two horizontal dots per terminal cell.
	plotWidth := min(width, max(1, (len(data)+1)/2))
	model := sparkline.New(
		plotWidth,
		height,
		sparkline.WithNoAutoMaxValue(),
		sparkline.WithMaxValue(float64(peak)),
	)

	// Resample to the chart capacity without inventing observations.
	for i := 0; i < plotWidth; i++ {
		start := i * len(data) / plotWidth
		end := (i + 1) * len(data) / plotWidth

		value := 0.0
		for _, sample := range data[start:end] {
			value = max(value, sample)
		}

		model.Push(value)
	}

	model.DrawBraille()

	lines := strings.Split(
		ansi.Strip(model.View()), "\n",
	)

	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "")
	}

	return strings.Join(lines, "\n")
}

func Peak(values []int) int {
	peak := 0
	for _, value := range values {
		peak = max(peak, value)
	}
	return peak
}

func PeakLabel(values []int) string {
	return fmt.Sprintf("Peak: %d requests / bucket", Peak(values))
}
