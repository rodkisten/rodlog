package main

import (
	"encoding/json"
	"io"
)

// writeRecoveryOverview emits a versioned, renderer-independent component payload.
func writeRecoveryOverview(w io.Writer, total, failed int, elapsed, p50, p95, p99 float64, metrics map[string]uint64, rows []recoveryResult) error {
	status := "passed"
	if failed > 0 {
		status = "failed"
	}
	mean := 0.0
	if total > 0 {
		mean = elapsed / float64(total)
	}
	return json.NewEncoder(w).Encode(map[string]any{
		"type": "overview",
		"schema_version": 1,
		"title": "Rodlog / Recovery Kitchen Sink",
		"status": status,
		"summary": map[string]any{"total": total, "passed": total-failed, "failed": failed},
		"latency": map[string]float64{"total_ms": elapsed, "mean_ms": mean, "p50_ms": p50, "p95_ms": p95, "p99_ms": p99},
		"metrics": metrics,
		"results": rows,
	})
}
