package recall

import (
	"errors"
	"sync"
	"testing"
)

func TestRecallLifecycle(t *testing.T) {
	session := New(1024)

	session.Observe([]byte("prompt"))

	session.Begin(false)
	session.Observe([]byte("hello "))
	session.Observe([]byte("world\n"))
	session.End(0, true)

	session.Observe([]byte("next prompt"))

	entry, err := session.Last(false)

	if err != nil ||
		string(entry.Output) != "hello world\n" {
		t.Fatalf("entry=%+v err=%v", entry, err)
	}

	if !entry.ExitKnown ||
		entry.ExitCode != 0 {
		t.Fatal("missing exit status")
	}

	if entry.FinishedAt.Before(entry.StartedAt) {
		t.Fatal("invalid timestamps")
	}
}

func TestRecallExclusion(t *testing.T) {
	session := New(1024)

	session.Begin(false)
	session.Observe([]byte("previous output"))
	session.End(0, true)

	session.Begin(true)
	session.Observe([]byte("clipboard feedback"))
	session.End(0, true)

	entry, err := session.Last(false)

	if err != nil ||
		string(entry.Output) != "previous output" {
		t.Fatal("excluded command replaced capture")
	}

	session.Begin(false)
	session.Observe([]byte("sensitive"))
	session.Exclude()
	session.Observe([]byte("ignored"))
	session.End(0, true)

	entry, err = session.Last(false)

	if err != nil ||
		string(entry.Output) != "previous output" {
		t.Fatal("late exclusion failed")
	}
}

func TestRecallOverflow(t *testing.T) {
	session := New(4)

	session.Begin(false)
	session.Observe([]byte("1234"))
	session.Observe([]byte("5"))
	session.End(0, true)

	_, err := session.Last(false)

	if !errors.Is(err, ErrOverflow) {
		t.Fatalf("unexpected error: %v", err)
	}

	session.Begin(false)
	session.Observe([]byte("ok"))
	session.End(0, true)

	entry, err := session.Last(false)

	if err != nil ||
		string(entry.Output) != "ok" {
		t.Fatal("overflow recovery failed")
	}
}

func TestRecallFailure(t *testing.T) {
	session := New(1024)

	session.Begin(false)
	session.Observe([]byte("failed"))
	session.End(7, true)

	session.Begin(false)
	session.Observe([]byte("success"))
	session.End(0, true)

	entry, err := session.Last(true)

	if err != nil ||
		entry.ExitCode != 7 ||
		string(entry.Output) != "failed" {
		t.Fatal("last failure lost")
	}
}

func TestRecallSnapshotIsolation(t *testing.T) {
	session := New(1024)

	session.Begin(false)
	session.Observe([]byte("original"))
	session.End(0, true)

	entry, err := session.Last(false)

	if err != nil {
		t.Fatal(err)
	}

	entry.Output[0] = 'X'

	entry, err = session.Last(false)

	if err != nil ||
		string(entry.Output) != "original" {
		t.Fatal("snapshot mutated internal state")
	}
}

func TestRecallClear(t *testing.T) {
	session := New(1024)

	session.Begin(false)
	session.Observe([]byte("failed"))
	session.End(1, true)

	session.Clear()

	for _, failed := range []bool{false, true} {
		_, err := session.Last(failed)

		if !errors.Is(err, ErrUnavailable) {
			t.Fatal("clear retained output")
		}
	}
}

func TestRecallConcurrentSnapshots(t *testing.T) {
	session := New(1024)

	var group sync.WaitGroup

	group.Add(2)

	go func() {
		defer group.Done()

		for i := 0; i < 100; i++ {
			session.Begin(false)
			session.Observe([]byte("output"))
			session.End(0, true)
		}
	}()

	go func() {
		defer group.Done()

		for i := 0; i < 100; i++ {
			_, _ = session.Last(false)
		}
	}()

	group.Wait()
}
