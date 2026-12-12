package metrics

import (
	"sync"
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	now := time.Unix(1000, 0)
	engine := New(100, time.Minute)

	for i := 1; i <= 20; i++ {
		engine.Observe(Event{
			Time:        now.Add(-time.Duration(i) * time.Second),
			Status:      200,
			Method:      "GET",
			Path:        "/health",
			Duration:    time.Duration(i) * time.Millisecond,
			HasDuration: true,
		})
	}

	engine.Observe(Event{
		Time:   now,
		Status: 500,
		Method: "POST",
		Path:   "/import",
	})

	s := engine.Snapshot(now)

	if s.Requests != 21 || s.Failed != 1 {
		t.Fatalf("unexpected counts: %+v", s)
	}

	if s.Status[2] != 20 || s.Status[5] != 1 {
		t.Fatal(s.Status)
	}

	if s.P50 != 10*time.Millisecond ||
		s.P95 != 19*time.Millisecond ||
		s.P99 != 20*time.Millisecond {
		t.Fatal(s)
	}

	if s.LatencyCount != 20 {
		t.Fatal(s.LatencyCount)
	}

	if s.Endpoints[0].Path != "/health" {
		t.Fatal(s.Endpoints)
	}

	var total int

	for _, count := range s.Series {
		total += count
	}

	if total != s.Requests {
		t.Fatal(s.Series)
	}
}

func TestWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	engine := New(10, time.Minute)

	engine.Observe(Event{
		Time: now.Add(-2 * time.Minute),
	})

	engine.Observe(Event{
		Time: now.Add(time.Second),
	})

	engine.Observe(Event{
		Time: now,
	})

	s := engine.Snapshot(now)

	if s.Requests != 1 || s.UnknownStatus != 1 {
		t.Fatal(s)
	}
}

func TestBoundedRetention(t *testing.T) {
	now := time.Unix(1000, 0)
	engine := New(3, time.Minute)

	for i := 0; i < 10; i++ {
		engine.Observe(Event{Time: now})
	}

	s := engine.Snapshot(now)

	if s.Requests != 3 || !s.Truncated {
		t.Fatal(s)
	}
}

func TestMissingLatency(t *testing.T) {
	engine := New(10, time.Minute)
	now := time.Now()

	engine.Observe(Event{
		Time:   now,
		Status: 200,
	})

	if s := engine.Snapshot(now); s.LatencyCount != 0 {
		t.Fatal(s)
	}
}

func TestConcurrentObservations(t *testing.T) {
	engine := New(1000, time.Minute)
	now := time.Now()

	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < 100; j++ {
				engine.Observe(Event{
					Time:   now,
					Status: 200,
				})

				engine.Snapshot(now)
			}
		}()
	}

	wg.Wait()

	if s := engine.Snapshot(now); s.Requests != 1000 {
		t.Fatal(s.Requests)
	}
}
