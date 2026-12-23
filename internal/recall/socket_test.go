package recall

import (
	"bytes"
	"net"
	"os"
	"path/filepath"
	"testing"
)

func privateSocket(t *testing.T) string {
	t.Helper()

	dir, err := os.MkdirTemp(
		"/tmp",
		"rodlog-recall-test.",
	)

	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		os.RemoveAll(dir)
	})

	return filepath.Join(dir, "s")
}

func TestRecallSocketLifecycle(t *testing.T) {
	path := privateSocket(t)

	session := New(1024)

	server, err := Listen(path, session)

	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	info, err := os.Stat(path)

	if err != nil ||
		info.Mode().Perm() != 0600 {
		t.Fatal("unsafe socket permissions")
	}

	if _, err := Fetch(path, false); err == nil {
		t.Fatal("empty recall accepted")
	}

	session.Begin(false)
	session.Observe([]byte("failed\n"))
	session.End(7, true)

	session.Begin(false)
	session.Observe([]byte("success\n"))
	session.End(0, true)

	entry, err := Fetch(path, false)

	if err != nil ||
		string(entry.Output) != "success\n" ||
		entry.ExitCode != 0 {
		t.Fatalf("entry=%+v err=%v", entry, err)
	}

	entry, err = Fetch(path, true)

	if err != nil ||
		string(entry.Output) != "failed\n" ||
		entry.ExitCode != 7 {
		t.Fatalf("entry=%+v err=%v", entry, err)
	}

	server.Close()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("socket was not removed")
	}
}

func TestRecallSocketIsolation(t *testing.T) {
	a := New(1024)
	b := New(1024)

	pathA := privateSocket(t)
	pathB := privateSocket(t)

	serverA, err := Listen(pathA, a)

	if err != nil {
		t.Fatal(err)
	}

	defer serverA.Close()

	serverB, err := Listen(pathB, b)

	if err != nil {
		t.Fatal(err)
	}

	defer serverB.Close()

	a.Begin(false)
	a.Observe([]byte("session A"))
	a.End(0, true)

	b.Begin(false)
	b.Observe([]byte("session B"))
	b.End(0, true)

	for path, expected := range map[string]string{
		pathA: "session A",
		pathB: "session B",
	} {
		entry, err := Fetch(path, false)

		if err != nil ||
			string(entry.Output) != expected {
			t.Fatal("session isolation failed")
		}
	}
}

func TestRecallSocketRejectsPublicDirectory(t *testing.T) {
	path := privateSocket(t)

	if err := os.Chmod(
		filepath.Dir(path),
		0755,
	); err != nil {
		t.Fatal(err)
	}

	server, err := Listen(path, New(1024))

	if err == nil {
		server.Close()
		t.Fatal("public directory accepted")
	}
}

func TestRecallSocketLargePayload(t *testing.T) {
	path := privateSocket(t)

	session := New(DefaultMaxBytes)

	payload := bytes.Repeat(
		[]byte("a"),
		DefaultMaxBytes,
	)

	session.Begin(false)
	session.Observe(payload)
	session.End(0, true)

	server, err := Listen(path, session)

	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	entry, err := Fetch(path, false)

	if err != nil ||
		!bytes.Equal(entry.Output, payload) {
		t.Fatal("large payload transport failed")
	}
}

func TestRecallSocketInvalidRequest(t *testing.T) {
	path := privateSocket(t)

	server, err := Listen(path, New(1024))

	if err != nil {
		t.Fatal(err)
	}

	defer server.Close()

	conn, err := net.Dial("unix", path)

	if err != nil {
		t.Fatal(err)
	}

	_, _ = conn.Write(
		[]byte(`{"unknown":true}`),
	)

	conn.Close()
}
