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
		{time.Nanosecond, "0.000001ms"},
		{30 * time.Nanosecond, "0.00003ms"},
		{4820 * time.Nanosecond, "0.00482ms"},
		{time.Microsecond, "0.001ms"},
		{128 * time.Microsecond, "0.128ms"},
		{999 * time.Microsecond, "0.999ms"},
		{time.Millisecond, "1ms"},
		{8124 * time.Microsecond, "8.124ms"},
		{148320 * time.Microsecond, "148.32ms"},
		{999999999 * time.Nanosecond, "999.999999ms"},
		{time.Second, "1s"},
		{time.Second + time.Nanosecond, "1.000000001s"},
		{1240 * time.Millisecond, "1.24s"},
		{1500 * time.Millisecond, "1.5s"},
		{12800 * time.Millisecond, "12.8s"},
		{59999 * time.Millisecond, "59.999s"},
		{time.Minute, "1m"},
		{84 * time.Second, "1m 24s"},
		{84250 * time.Millisecond, "1m 24.25s"},
		{time.Hour, "1h"},
		{
			2*time.Hour + 14*time.Minute,
			"2h 14m",
		},
		{
			time.Hour + time.Nanosecond,
			"1h 0.000001ms",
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

func TestTerminalPositiveDurationNeverZero(t *testing.T) {
	for _, d := range []time.Duration{
		1,
		10,
		30,
		99,
		100,
		999,
		1000,
		999999,
		1000000,
		999999999,
	} {
		if formatTerminalDuration(d) == "0ms" {
			t.Fatalf(
				"positive duration lost: %dns",
				d,
			)
		}
	}
}
