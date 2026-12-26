package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rodkisten/rodlog/internal/controlplane"
)

func TestControlShadowLifecycle(t *testing.T) {
	directory, err := os.MkdirTemp(
		"/tmp",
		"rodlog-shadow-",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(directory)

	path := filepath.Join(directory, "s")

	t.Setenv("RODLOG_CONTROL_ENABLED", "1")
	t.Setenv(controlplane.SocketEnv, path)

	s := startControlShadow("test")
	if s == nil {
		t.Fatal("receiver unavailable")
	}
	defer s.Close()

	for range 32 {
		err := controlplane.SendDatagram(
			path,
			"test",
			"RLC1;test;step;VALIDATE",
			20*time.Millisecond,
		)
		if err != nil {
			t.Fatal(err)
		}
	}

	s.Close()
	s.Close()

	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("socket remains: %v", err)
	}
}

func TestControlShadowDisabled(t *testing.T) {
	t.Setenv("RODLOG_CONTROL_ENABLED", "0")

	if s := startControlShadow("test"); s != nil {
		s.Close()
		t.Fatal("unexpected receiver")
	}
}

func TestControlShadowRejectPublicDirectory(t *testing.T) {
	directory := t.TempDir()

	if err := os.Chmod(directory, 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("RODLOG_CONTROL_ENABLED", "1")
	t.Setenv(
		controlplane.SocketEnv,
		filepath.Join(directory, "s"),
	)

	if s := startControlShadow("test"); s != nil {
		s.Close()
		t.Fatal("public directory accepted")
	}
}
