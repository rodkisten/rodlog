package dashboard

import (
	"testing"
	"time"

	"github.com/rodkisten/rodlog/prism/metrics"
)

func TestSourceRetention(t *testing.T) {
	source := NewSource()
	now := time.Now()

	for i := 0; i < 300; i++ {
		source.Observe(metrics.Event{
			Time:   now,
			Status: 200,
		})
	}

	s := source.Snapshot(now)

	if s.Total != 300 ||
		s.Metrics.Requests != 300 ||
		len(s.Recent) != 200 {
		t.Fatal(s)
	}
}

func TestSourceEOF(t *testing.T) {
	source := NewSource()
	source.Finish(nil)

	if !source.Snapshot(time.Now()).Finished {
		t.Fatal("missing EOF")
	}
}

func TestSourceSnapshotIsolation(t *testing.T) {
	source := NewSource()
	now := time.Now()

	source.Observe(metrics.Event{
		Time: now,
		Path: "/health",
	})

	s := source.Snapshot(now)
	s.Recent[0].Path = "/modified"

	if source.Snapshot(now).Recent[0].Path != "/health" {
		t.Fatal("snapshot mutated source")
	}
}

func TestSourcePreservesFinalWindow(t *testing.T) {
	source := NewSource()

	source.Observe(metrics.Event{
		Time:   time.Now(),
		Status: 200,
	})

	source.Finish(nil)

	s := source.Snapshot(
		time.Now().Add(10 * time.Minute),
	)

	if !s.Finished || s.Metrics.Requests != 1 {
		t.Fatal(s)
	}
}
