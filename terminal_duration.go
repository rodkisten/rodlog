package rodlog

import (
	"fmt"
	"strings"
	"time"
)

// formatTerminalDuration formats elapsed time for compact
// terminal status segments without losing short durations.
func formatTerminalDuration(d time.Duration) string {
	if d <= 0 {
		return "0ms"
	}

	if d < time.Millisecond {
		return "<1ms"
	}

	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}

	if d < time.Minute {
		precision := 2

		if d >= 10*time.Second {
			precision = 1
		}

		unit := 10 * time.Millisecond

		if precision == 1 {
			unit = 100 * time.Millisecond
		}

		d = d.Truncate(unit)

		value := fmt.Sprintf(
			"%.*f",
			precision,
			d.Seconds(),
		)

		value = strings.TrimRight(value, "0")
		value = strings.TrimRight(value, ".")

		return value + "s"
	}

	if d < time.Hour {
		minutes := int(d / time.Minute)
		seconds := int(d % time.Minute / time.Second)

		if seconds == 0 {
			return fmt.Sprintf("%dm", minutes)
		}

		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}

	hours := int(d / time.Hour)
	minutes := int(d % time.Hour / time.Minute)

	if minutes == 0 {
		return fmt.Sprintf("%dh", hours)
	}

	return fmt.Sprintf("%dh %dm", hours, minutes)
}
