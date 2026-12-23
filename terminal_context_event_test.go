package rodlog

import (
	"encoding/base64"
	"github.com/charmbracelet/x/ansi"
	"path/filepath"
	"strings"
	"testing"
)

func contextFrame(marker, directory string) string {
	return "\x1b]777;rodlog;" + marker + ";cwd;" +
		base64.StdEncoding.EncodeToString(
			[]byte(directory),
		) + "\x07"
}

func TestContextEventDirectory(t *testing.T) {
	s := TerminalStream{
		Marker: "context-test",
	}

	directory := t.TempDir()

	got := s.TransformChunk(
		[]byte(contextFrame(s.Marker, directory)),
	)

	if len(got) != 0 {
		t.Fatalf("metadata leaked: %q", got)
	}

	if s.ProjectDirectory != directory {
		t.Fatalf("directory: %q", s.ProjectDirectory)
	}
}

func TestContextEventFragmentation(t *testing.T) {
	directory := t.TempDir()
	frame := contextFrame("context-test", directory)

	for split := 1; split < len(frame); split++ {
		s := TerminalStream{
			Marker: "context-test",
		}

		first := s.TransformChunk(
			[]byte(frame[:split]),
		)

		second := s.TransformChunk(
			[]byte(frame[split:]),
		)

		if len(first)+len(second) != 0 {
			t.Fatalf("metadata leaked at %d", split)
		}

		if s.ProjectDirectory != directory {
			t.Fatalf("incorrect directory at %d", split)
		}
	}
}

func TestContextEventProjectSwitch(t *testing.T) {
	root := t.TempDir()

	s := TerminalStream{
		Marker: "context-test",
		ProjectConfig: ProjectConfig{
			Roots: []string{root},
		},
		Width: func() int { return 58 },
	}

	begin := "\x1b]777;rodlog;" +
		s.Marker + ";begin\x07"

	s.TransformChunk([]byte(begin))

	for _, name := range []string{
		"orb", "jardim", "orb",
	} {
		directory := filepath.Join(root, name)

		s.TransformChunk(
			[]byte(contextFrame(s.Marker, directory)),
		)

		got := string(s.TransformChunk(
			[]byte("=== BUILD ===\n"),
		))

		plain := ansi.Strip(got)
		expected := strings.ToUpper(name)

		if !strings.Contains(
			plain,
			" "+expected+" ",
		) {
			t.Fatalf(
				"missing project badge %q: %q",
				expected,
				plain,
			)
		}

		if !strings.Contains(plain, " BUILD ") {
			t.Fatalf(
				"missing step title: %q",
				plain,
			)
		}

		if !strings.Contains(plain, "\uE0B0") {
			t.Fatalf(
				"missing Powerline boundary: %q",
				plain,
			)
		}
	}
}

func TestContextEventInvalidPayload(t *testing.T) {
	for _, payload := range []string{
		"",
		"invalid!",
		base64.StdEncoding.EncodeToString(
			[]byte("relative/path"),
		),
		base64.StdEncoding.EncodeToString(
			[]byte("/tmp/\x1b"),
		),
		strings.Repeat("A", maxContextPayload+1),
	} {
		if _, ok := decodeContextDirectory(payload); ok {
			t.Fatalf("invalid payload accepted")
		}
	}
}

func TestContextEventForeignSession(t *testing.T) {
	s := TerminalStream{
		Marker:           "local-session",
		ProjectDirectory: "/original",
	}

	s.TransformChunk([]byte(
		contextFrame("foreign-session", "/foreign"),
	))

	if s.ProjectDirectory != "/original" {
		t.Fatal("foreign context accepted")
	}
}
