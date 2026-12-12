package metrics

import (
	"math"
	"time"
)

// percentile uses the nearest-rank method on sorted samples.
func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}

	index := int(math.Ceil(p*float64(len(sorted)))) - 1

	index = max(0, min(index, len(sorted)-1))

	return sorted[index]
}
