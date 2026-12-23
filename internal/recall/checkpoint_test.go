package recall

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckpointPreservesCompletedOutput(t *testing.T) {
	source := New(1024)

	source.Begin(false)
	source.Observe([]byte("failed command"))
	source.End(7, true)

	source.Begin(false)
	source.Observe([]byte("successful command"))
	source.End(0, true)

	checkpoint, err := source.Checkpoint()
	if err != nil {
		t.Fatal(err)
	}

	target := New(1024)

	if err := target.Restore(checkpoint); err != nil {
		t.Fatal(err)
	}

	checkpoint.Destroy()
	source.Clear()

	latest, err := target.Last(false)
	if err != nil ||
		string(latest.Output) != "successful command" ||
		latest.ExitCode != 0 {
		t.Fatalf("latest: %+v, %v", latest, err)
	}

	failed, err := target.Last(true)
	if err != nil ||
		string(failed.Output) != "failed command" ||
		failed.ExitCode != 7 {
		t.Fatalf("failed: %+v, %v", failed, err)
	}
}

func TestCheckpointRejectsActiveCommand(t *testing.T) {
	session := New(1024)
	session.Begin(false)
	session.Observe([]byte("running"))

	if _, err := session.Checkpoint(); !errors.Is(
		err,
		ErrSessionActive,
	) {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := session.Restore(Checkpoint{}); !errors.Is(
		err,
		ErrSessionActive,
	) {
		t.Fatalf("unexpected restore error: %v", err)
	}

	session.End(0, true)

	entry, err := session.Last(false)
	if err != nil || string(entry.Output) != "running" {
		t.Fatal("active output was modified")
	}
}

func TestCheckpointRejectsOverflow(t *testing.T) {
	target := New(4)

	target.Begin(false)
	target.Observe([]byte("keep"))
	target.End(0, true)

	err := target.Restore(Checkpoint{
		Latest: &Entry{
			Output: []byte("too large"),
		},
	})

	if !errors.Is(err, ErrOverflow) {
		t.Fatalf("unexpected error: %v", err)
	}

	entry, err := target.Last(false)
	if err != nil || string(entry.Output) != "keep" {
		t.Fatal("failed restore modified existing output")
	}
}

func TestCheckpointRejectsInvalidFailure(t *testing.T) {
	session := New(1024)

	err := session.Restore(Checkpoint{
		Failed: &Entry{
			ExitKnown: true,
			ExitCode:  0,
		},
	})

	if err == nil {
		t.Fatal("accepted successful entry as failure")
	}
}

func TestTransportDetachPreservesSession(t *testing.T) {
	directory := t.TempDir()

	if err := os.Chmod(directory, 0700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, "s")
	session := New(1024)

	session.Begin(false)
	session.Observe([]byte("retained"))
	session.End(0, true)

	server, err := Listen(path, session)
	if err != nil {
		t.Fatal(err)
	}

	server.Detach()

	entry, err := session.Last(false)
	if err != nil || string(entry.Output) != "retained" {
		t.Fatal("detach destroyed session")
	}

	replacement, err := Listen(path, session)
	if err != nil {
		t.Fatal(err)
	}

	defer replacement.Close()

	entry, err = Fetch(path, false)
	if err != nil || string(entry.Output) != "retained" {
		t.Fatal("replacement lost session")
	}
}

func TestTransportCloseClearsSession(t *testing.T) {
	directory := t.TempDir()

	if err := os.Chmod(directory, 0700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, "s")
	session := New(1024)

	session.Begin(false)
	session.Observe([]byte("temporary"))
	session.End(0, true)

	server, err := Listen(path, session)
	if err != nil {
		t.Fatal(err)
	}

	server.Close()

	if _, err := session.Last(false); !errors.Is(
		err,
		ErrUnavailable,
	) {
		t.Fatalf("session was not cleared: %v", err)
	}
}
