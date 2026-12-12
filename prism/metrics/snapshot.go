package metrics

import (
	"sort"
	"time"
)

const seriesBuckets = 12

func summarize(
	events []Event,
	now time.Time,
	window time.Duration,
) Snapshot {
	out := Snapshot{
		Series: make([]int, seriesBuckets),
	}

	start := now.Add(-window)

	var durations []time.Duration

	type endpointKey struct {
		origin string
		method string
		path   string
	}

	endpoints := make(map[endpointKey]int)

	for _, event := range events {
		if event.Time.Before(start) || event.Time.After(now) {
			continue
		}

		out.Requests++

		if event.Status >= 100 && event.Status < 600 {
			out.Status[event.Status/100]++
		} else {
			out.UnknownStatus++
		}

		if event.Failed || event.Status >= 500 && event.Status < 600 {
			out.Failed++
		}

		if event.HasDuration && event.Duration >= 0 {
			durations = append(durations, event.Duration)
		}

		if event.Path != "" {
			key := endpointKey{
				event.Origin,
				event.Method,
				event.Path,
			}
			endpoints[key]++
		}

		fraction := float64(event.Time.Sub(start)) /
			float64(window)

		bucket := min(
			seriesBuckets-1,
			int(fraction*seriesBuckets),
		)

		out.Series[bucket]++
	}

	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	out.LatencyCount = len(durations)
	out.P50 = percentile(durations, 0.50)
	out.P95 = percentile(durations, 0.95)
	out.P99 = percentile(durations, 0.99)

	out.RequestsPerMin = float64(out.Requests) /
		window.Minutes()

	if out.Requests > 0 {
		out.FailureRate = float64(out.Failed) /
			float64(out.Requests)
	}

	for key, count := range endpoints {
		out.Endpoints = append(out.Endpoints, Endpoint{
			Origin: key.origin,
			Method: key.method,
			Path:   key.path,
			Count:  count,
		})
	}

	sort.Slice(out.Endpoints, func(i, j int) bool {
		a, b := out.Endpoints[i], out.Endpoints[j]

		if a.Count != b.Count {
			return a.Count > b.Count
		}

		if a.Origin != b.Origin {
			return a.Origin < b.Origin
		}

		if a.Method != b.Method {
			return a.Method < b.Method
		}

		return a.Path < b.Path
	})

	return out
}
