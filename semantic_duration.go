package rodlog

import (
	"math"
	"strconv"
)

func semanticMilliseconds(raw string) string {
	value, err := strconv.ParseFloat(raw, 64)

	if err != nil || value < 0 ||
		math.IsNaN(value) || math.IsInf(value, 0) {
		return raw
	}

	if value < 1000 {
		return strconv.FormatFloat(
			value, 'f', -1, 64,
		) + " ms"
	}

	if value < 60000 {
		return strconv.FormatFloat(
			value/1000, 'f', -1, 64,
		) + " s"
	}

	return strconv.FormatFloat(
		value/60000, 'f', 2, 64,
	) + " min"
}
