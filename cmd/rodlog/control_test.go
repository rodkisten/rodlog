package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/rodkisten/rodlog/internal/controlplane"
)

func TestControlCLI(t *testing.T) {
	r, err := controlplane.ListenDatagrams("test")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	t.Setenv("RODLOG_CONTROL_ENABLED", "1")
	t.Setenv("RODLOG_MACHINE_OUTPUT", "0")
	t.Setenv("RODLOG_TERMINAL_ACTIVE", "1")
	t.Setenv("RODLOG_TERMINAL_MARKER", "test")
	t.Setenv(controlplane.SocketEnv, r.Path())

	if code := runControl(
		[]string{"emit", "result", "1000:7"},
	); code != 0 {
		t.Fatal(code)
	}

	event, err := r.Read(time.Now().Add(time.Second))

	if err != nil ||
		event.Kind != controlplane.KindResult ||
		event.ExitCode != 7 ||
		event.Duration != time.Microsecond {
		t.Fatalf("event=%+v err=%v", event, err)
	}
}

func TestControlCLIFailOpen(t *testing.T) {
	t.Setenv("RODLOG_CONTROL_ENABLED", "1")
	t.Setenv("RODLOG_MACHINE_OUTPUT", "0")
	t.Setenv("RODLOG_TERMINAL_ACTIVE", "1")
	t.Setenv("RODLOG_TERMINAL_MARKER", "test")
	t.Setenv(
		controlplane.SocketEnv,
		filepath.Join(t.TempDir(), "missing"),
	)

	for _, args := range [][]string{
		{"emit", "step", "VALIDATE"},
		{"emit", "invalid", "payload"},
		{"emit", "result", "1:999"},
	} {
		if code := runControl(args); code != 0 {
			t.Fatalf("fail-open: %d", code)
		}
	}
}

func TestControlCLIMachineOutput(t *testing.T) {
	r, err := controlplane.ListenDatagrams("test")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	t.Setenv("RODLOG_CONTROL_ENABLED", "1")
	t.Setenv("RODLOG_MACHINE_OUTPUT", "1")
	t.Setenv("RODLOG_TERMINAL_ACTIVE", "1")
	t.Setenv("RODLOG_TERMINAL_MARKER", "test")
	t.Setenv(controlplane.SocketEnv, r.Path())

	runControl([]string{"emit", "step", "VALIDATE"})

	if _, err := r.Read(
		time.Now().Add(10 * time.Millisecond),
	); err == nil {
		t.Fatal("machine output emitted metadata")
	}
}
