package dashboard

import (
	"strings"
	"testing"
	"time"

	"github.com/rodkisten/rodlog/prism/metrics"
)

func TestLatencyWithoutSamples(t *testing.T) {
	output := latencyContent(metrics.Snapshot{}, 40)

	if !strings.Contains(output, "No explicit latency samples") {
		t.Fatal(output)
	}
}

func TestLatencyPercentiles(t *testing.T) {
	output := latencyContent(metrics.Snapshot{
		LatencyCount: 100,
		P50:          24 * time.Millisecond,
		P95:          82 * time.Millisecond,
		P99:          146 * time.Millisecond,
	}, 58)

	for _, expected := range []string{
		"24ms", "82ms", "146ms", "100 latency samples",
	} {
		if !strings.Contains(output, expected) {
			t.Fatal(expected, output)
		}
	}
}
