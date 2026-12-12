package dashboard

import (
	"fmt"
	"strings"
	"time"

	"github.com/rodkisten/rodlog/prism/metrics"
)

func latencyContent(s metrics.Snapshot, width int) string {
	if s.LatencyCount == 0 {
		return mutedStyle.Render("No explicit latency samples")
	}

	values := []struct {
		label string
		value time.Duration
	}{
		{"p50", s.P50},
		{"p95", s.P95},
		{"p99", s.P99},
	}

	barWidth := max(1, min(24, width-20))
	peak := s.P99

	lines := make([]string, 0, 4)

	for _, item := range values {
		size := 0

		if peak > 0 {
			size = int(
				float64(item.value) /
					float64(peak) *
					float64(barWidth),
			)
		}

		size = max(0, min(barWidth, size))

		if item.value > 0 && size == 0 {
			size = 1
		}

		bar := accentStyle.Render(
			strings.Repeat("━", size),
		) + mutedStyle.Render(
			strings.Repeat("·", barWidth-size),
		)

		lines = append(lines,
			fmt.Sprintf(
				"%s  %s  %s",
				mutedStyle.Render(item.label),
				bar,
				item.value.Round(time.Microsecond),
			),
		)
	}

	lines = append(lines,
		mutedStyle.Render(fmt.Sprintf(
			"%d latency samples", s.LatencyCount,
		)),
	)

	return strings.Join(lines, "\n")
}
