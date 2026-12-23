package rodlog

import (
	"fmt"
	"strings"
	"time"
)

// formatTerminalDuration preserves nanosecond precision
// while selecting a compact human-readable unit.
func formatTerminalDuration(d time.Duration) string {
	if d <= 0 {
		return "0ms"
	}

	if d < time.Second {
		return formatDurationDecimal(
			int64(d),
			int64(time.Millisecond),
			6,
		) + "ms"
	}

	if d < time.Minute {
		return formatDurationDecimal(
			int64(d),
			int64(time.Second),
			9,
		) + "s"
	}

	if d < time.Hour {
		minutes := int64(d / time.Minute)
		remainder := d % time.Minute

		if remainder == 0 {
			return fmt.Sprintf("%dm", minutes)
		}

		return fmt.Sprintf(
			"%dm %ss",
			minutes,
			formatDurationDecimal(
				int64(remainder),
				int64(time.Second),
				9,
			),
		)
	}

	hours := int64(d / time.Hour)
	remainder := d % time.Hour

	if remainder == 0 {
		return fmt.Sprintf("%dh", hours)
	}

	return fmt.Sprintf(
		"%dh %s",
		hours,
		formatTerminalDuration(remainder),
	)
}

// Integer arithmetic avoids floating-point artifacts,
// rounding to zero and scientific notation.
func formatDurationDecimal(
	value int64,
	unit int64,
	precision int,
) string {
	whole := value / unit
	remainder := value % unit

	if remainder == 0 {
		return fmt.Sprintf("%d", whole)
	}

	fraction := fmt.Sprintf(
		"%0*d",
		precision,
		remainder,
	)

	fraction = strings.TrimRight(fraction, "0")

	return fmt.Sprintf(
		"%d.%s",
		whole,
		fraction,
	)
}
