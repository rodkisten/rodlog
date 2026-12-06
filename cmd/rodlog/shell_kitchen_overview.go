package main

import (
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
	components := []map[string]any{
        {"type":"test-results","counts":map[string]int{"tests":total,"pass":total-failed,"fail":failed},"results":rows},
        {"type":"metric-grid","counts":map[string]int{"total":total,"passed":total-failed,"failed":failed}},
        {"type":"duration-chart","items":[]map[string]any{{"label":"p50","duration_ms":p50},{"label":"p95","duration_ms":p95},{"label":"p99","duration_ms":p99}}},
        {"type":"cache-stats","metrics":metrics},
    }
    return writeOverview(w,"Rodlog / Recovery Kitchen Sink",status,components,map[string]any{
		"summary": map[string]any{"total": total, "passed": total-failed, "failed": failed},
		"latency": map[string]float64{"total_ms": elapsed, "mean_ms": mean, "p50_ms": p50, "p95_ms": p95, "p99_ms": p99},
		"metrics": metrics,
		"results": rows,
	})
}
