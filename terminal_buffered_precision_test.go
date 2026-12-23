package rodlog

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestBufferedSourcePrecision(t *testing.T) {
	cases := []struct {
		duration time.Duration
		expected string
	}{
		{time.Nanosecond, "0.000001ms"},
		{30 * time.Nanosecond, "0.00003ms"},
		{4820 * time.Nanosecond, "0.00482ms"},
		{8124 * time.Microsecond, "8.124ms"},
		{148320 * time.Microsecond, "148.32ms"},
		{1240 * time.Millisecond, "1.24s"},
	}

	for _, tc := range cases {
		t.Run(tc.expected, func(t *testing.T) {
			stream := TerminalStream{
				Marker: "precision-test",
				Width: func() int {
					return 100
				},
			}

			input := fmt.Sprintf(
				"\x1b]777;rodlog;precision-test;begin\x07"+
					"=== CLOCK TEST ===\n"+
					"$ true\n"+
					"RODLOG DURATION NS: %d\n"+
					"EXIT CODE: 0\n"+
					"=== NEXT STEP ===\n"+
					"\x1b]777;rodlog;precision-test;end\x07",
				tc.duration.Nanoseconds(),
			)

			output := string(
				stream.TransformChunk([]byte(input)),
			)

			if !strings.Contains(output, tc.expected) {
				t.Fatalf(
					"missing duration %q in %q",
					tc.expected,
					output,
				)
			}

			if strings.Contains(
				output,
				"RODLOG DURATION NS:",
			) {
				t.Fatalf(
					"internal metadata leaked: %q",
					output,
				)
			}
		})
	}
}

func TestBufferedSourceDurationReset(t *testing.T) {
	stream := TerminalStream{
		Marker: "reset-test",
		Width: func() int {
			return 100
		},
	}

	input := "\x1b]777;rodlog;reset-test;begin\x07" +
		"=== FIRST ===\n" +
		"RODLOG DURATION NS: 30\n" +
		"EXIT CODE: 0\n" +
		"=== SECOND ===\n"

	output := string(
		stream.TransformChunk([]byte(input)),
	)

	if !strings.Contains(output, "0.00003ms") {
		t.Fatalf(
			"first duration missing: %q",
			output,
		)
	}

	if stream.stepSourceDurationKnown {
		t.Fatal(
			"source duration leaked into next step",
		)
	}
}
