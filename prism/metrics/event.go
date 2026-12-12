package metrics

import "time"

// Event represents a normalized observation from any adapter.
type Event struct {
	Time        time.Time
	Origin      string
	Method      string
	Path        string
	Status      int
	Duration    time.Duration
	HasDuration bool
	Failed      bool
}

type Endpoint struct {
	Origin string
	Method string
	Path   string
	Count  int
}

type Snapshot struct {
	Requests       int
	Failed         int
	UnknownStatus  int
	Status         [6]int
	LatencyCount   int
	P50            time.Duration
	P95            time.Duration
	P99            time.Duration
	RequestsPerMin float64
	FailureRate    float64
	Endpoints      []Endpoint
	Series         []int
	Truncated      bool
}
