package rodlog

import (
	"testing"
	"time"
)

func TestTerminalAdaptiveDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{-time.Second, "0ms"},
		{0, "0ms"},
		{time.Nanosecond, "<1ms"},
		{999 * time.Microsecond, "<1ms"},
		{time.Millisecond, "1ms"},
		{8 * time.Millisecond, "8ms"},
		{148 * time.Millisecond, "148ms"},
		{999 * time.Millisecond, "999ms"},
		{time.Second, "1s"},
		{1010 * time.Millisecond, "1.01s"},
		{1240 * time.Millisecond, "1.24s"},
		{1500 * time.Millisecond, "1.5s"},
		{9999 * time.Millisecond, "9.99s"},
		{10 * time.Second, "10s"},
		{12800 * time.Millisecond, "12.8s"},
		{59999 * time.Millisecond, "59.9s"},
		{time.Minute, "1m"},
		{84 * time.Second, "1m 24s"},
		{time.Hour, "1h"},
		{
			2*time.Hour + 14*time.Minute,
			"2h 14m",
		},
	}

	for _, test := range tests {
		t.Run(test.expected, func(t *testing.T) {
			actual := formatTerminalDuration(
				test.duration,
			)

			if actual != test.expected {
				t.Fatalf(
					"duration %s: got %q, want %q",
					test.duration,
					actual,
					test.expected,
				)
			}
		})
	}
}
