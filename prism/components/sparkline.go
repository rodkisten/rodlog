package components

import (
	"math"
	"strings"
)

// Sparkline visualizes finite samples without interpolation.
func Sparkline(samples []float64, theme Theme) string {
	if len(samples) == 0 {
		return ""
	}

	min, max := math.Inf(1), math.Inf(-1)

	for _, value := range samples {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			continue
		}

		if value < min {
			min = value
		}

		if value > max {
			max = value
		}
	}

	levels := []rune("▁▂▃▄▅▆▇█")
	var out strings.Builder

	for _, value := range samples {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			out.WriteRune(' ')
			continue
		}

		index := 3

		if max > min {
			index = int(math.Round(
				(value - min) / (max - min) * 7,
			))
		}

		if index < 0 {
			index = 0
		}

		if index > 7 {
			index = 7
		}

		out.WriteRune(levels[index])
	}

	return theme.Accent.Render(out.String())
}
