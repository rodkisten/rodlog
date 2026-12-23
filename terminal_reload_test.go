package rodlog

import (
	"bytes"
	"errors"
	"testing"

	"github.com/rodkisten/rodlog/internal/recall"
)

func reloadTestMarker(event string) []byte {
	return []byte(
		"\x1b]777;rodlog;reload-test;" +
			event + "\x07",
	)
}

func TestReloadRejectsUnsafeState(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*TerminalStream)
	}{
		{
			name: "missing protocol",
			mutate: func(s *TerminalStream) {
				s.Marker = ""
			},
		},
		{
			name: "active command",
			mutate: func(s *TerminalStream) {
				s.active = true
			},
		},
		{
			name: "alternate screen",
			mutate: func(s *TerminalStream) {
				s.alternate = true
			},
		},
		{
			name: "partial ANSI",
			mutate: func(s *TerminalStream) {
				s.state = 2
			},
		},
		{
			name: "partial OSC",
			mutate: func(s *TerminalStream) {
				s.pending = []byte("\x1b]777")
			},
		},
		{
			name: "unfinished step",
			mutate: func(s *TerminalStream) {
				s.stepLabel = "BUILD"
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &TerminalStream{
				Marker: "reload-test",
			}

			tt.mutate(s)

			if s.ReloadReady() {
				t.Fatal("unsafe reload accepted")
			}

			_, err := s.ReloadCheckpoint()

			if !errors.Is(err, ErrUnsafeReload) {
				t.Fatalf("unexpected error: %v", err)
			}

			err = s.RestoreReloadState(
				ReloadState{},
			)

			if !errors.Is(err, ErrUnsafeReload) {
				t.Fatalf("unsafe restore: %v", err)
			}
		})
	}
}

func TestReloadCommandBoundary(t *testing.T) {
	s := &TerminalStream{
		Marker:  "reload-test",
		NoColor: true,
		Recall:  recall.New(1024),
	}

	s.TransformChunk(
		reloadTestMarker("begin"),
	)

	if s.ReloadReady() {
		t.Fatal("active command accepted")
	}

	s.TransformChunk([]byte("hello\n"))

	end := reloadTestMarker("end")

	for _, b := range end[:len(end)-1] {
		s.TransformChunk([]byte{b})

		if s.ReloadReady() {
			t.Fatal("fragmented boundary accepted")
		}
	}

	s.TransformChunk(end[len(end)-1:])

	if !s.ReloadReady() {
		t.Fatal("completed boundary rejected")
	}

	entry, err := s.Recall.Last(false)

	if err != nil ||
		string(entry.Output) != "hello\n" {
		t.Fatalf("recall: %v, %v", entry, err)
	}
}

func TestReloadPreservesContext(t *testing.T) {
	source := &TerminalStream{
		Marker:           "reload-test",
		ProjectDirectory: "/tmp/project",
		GitRemote:        "https://github.com/test/project",
		commitBase:       "https://github.com/test/project/commit/",
		commitRemoteSeen: true,
		partial:          true,
		styles:           styleForeground,
		promptTail:       [4]byte{'t', 'e', 's', 't'},
	}

	state, err := source.ReloadCheckpoint()

	if err != nil {
		t.Fatal(err)
	}

	target := &TerminalStream{
		Marker: "reload-test",
	}

	if err := target.RestoreReloadState(state); err != nil {
		t.Fatal(err)
	}

	actual, err := target.ReloadCheckpoint()

	if err != nil || actual != state {
		t.Fatalf("state mismatch: %+v", actual)
	}
}

func TestReloadPreservesRecallOwnership(t *testing.T) {
	session := recall.New(1024)

	source := &TerminalStream{
		Marker:  "reload-test",
		NoColor: true,
		Recall:  session,
	}

	source.TransformChunk(
		reloadTestMarker("begin"),
	)

	source.TransformChunk([]byte("retained\n"))

	source.TransformChunk(
		reloadTestMarker("end"),
	)

	state, err := source.ReloadCheckpoint()

	if err != nil {
		t.Fatal(err)
	}

	target := &TerminalStream{
		Marker:  "reload-test",
		NoColor: true,
		Recall:  session,
	}

	if err := target.RestoreReloadState(state); err != nil {
		t.Fatal(err)
	}

	entry, err := target.Recall.Last(false)

	if err != nil ||
		!bytes.Equal(entry.Output, []byte("retained\n")) {
		t.Fatal("replacement lost recall memory")
	}

	target.TransformChunk(
		reloadTestMarker("begin"),
	)

	target.TransformChunk([]byte("replacement\n"))

	target.TransformChunk(
		reloadTestMarker("end"),
	)

	entry, err = session.Last(false)

	if err != nil ||
		string(entry.Output) != "replacement\n" {
		t.Fatal("replacement failed to capture")
	}
}

func TestReloadMixedCommandBoundaries(t *testing.T) {
	s := &TerminalStream{
		Marker:  "reload-test",
		NoColor: true,
	}

	s.TransformChunk(
		reloadTestMarker("begin"),
	)

	data := append(
		reloadTestMarker("end"),
		reloadTestMarker("begin")...,
	)

	data = append(data, []byte("running\n")...)

	s.TransformChunk(data)

	if s.ReloadReady() {
		t.Fatal("new command already started")
	}
}
