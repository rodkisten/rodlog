package controlplane

import (
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

const marker = "control-test"

func TestParse(t *testing.T) {
	directory := "/tmp/rodlog workspace"

	encoded := base64.StdEncoding.
		EncodeToString([]byte(directory))

	tests := []struct {
		name  string
		frame string
		want  Event
		err   error
	}{
		{
			name:  "directory",
			frame: "RLC1;control-test;cwd;" + encoded,
			want: Event{
				Kind:      KindDirectory,
				Directory: directory,
			},
		},
		{
			name:  "step",
			frame: "RLC1;control-test;step;TYPECHECK",
			want: Event{
				Kind: KindStep,
				Step: "TYPECHECK",
			},
		},
		{
			name:  "result",
			frame: "RLC1;control-test;result;1000:7",
			want: Event{
				Kind:     KindResult,
				Duration: time.Microsecond,
				ExitCode: 7,
			},
		},
		{
			name:  "maximum exit",
			frame: "RLC1;control-test;result;0:255",
			want: Event{
				Kind:     KindResult,
				ExitCode: 255,
			},
		},
		{
			name:  "wrong session",
			frame: "RLC1;other;step;BUILD",
			err:   ErrSession,
		},
		{
			name:  "wrong version",
			frame: "RLC2;control-test;step;BUILD",
			err:   ErrFrame,
		},
		{
			name:  "unknown event",
			frame: "RLC1;control-test;other;BUILD",
			err:   ErrFrame,
		},
		{
			name:  "invalid base64",
			frame: "RLC1;control-test;cwd;invalid",
			err:   ErrPayload,
		},
		{
			name:  "relative directory",
			frame: "RLC1;control-test;cwd;dG1w",
			err:   ErrPayload,
		},
		{
			name: "directory control byte",
			frame: "RLC1;control-test;cwd;" +
				base64.StdEncoding.EncodeToString(
					[]byte("/tmp/\x1b"),
				),
			err: ErrPayload,
		},
		{
			name:  "negative duration",
			frame: "RLC1;control-test;result;-1:0",
			err:   ErrPayload,
		},
		{
			name:  "duration overflow",
			frame: "RLC1;control-test;result;9223372036854775808:0",
			err:   ErrPayload,
		},
		{
			name:  "exit overflow",
			frame: "RLC1;control-test;result;1:256",
			err:   ErrPayload,
		},
		{
			name:  "extra delimiter",
			frame: "RLC1;control-test;step;BUILD;extra",
			err:   ErrPayload,
		},
		{
			name:  "escape injection",
			frame: "RLC1;control-test;step;\x1b",
			err:   ErrPayload,
		},
		{
			name:  "empty payload",
			frame: "RLC1;control-test;step;",
			err:   ErrPayload,
		},
		{
			name:  "carriage return",
			frame: "RLC1;control-test;step;BUILD\r",
			err:   ErrPayload,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(marker, tt.frame)

			if !errors.Is(err, tt.err) {
				t.Fatalf(
					"error = %v, want %v",
					err,
					tt.err,
				)
			}

			if got != tt.want {
				t.Fatalf(
					"event = %+v, want %+v",
					got,
					tt.want,
				)
			}
		})
	}
}

func newTestDecoder(t testing.TB) *Decoder {
	t.Helper()

	d, err := NewDecoder(marker)

	if err != nil {
		t.Fatal(err)
	}

	return d
}

func TestInvalidMarkers(t *testing.T) {
	for _, value := range []string{
		"",
		"invalid;marker",
		"invalid\nmarker",
		strings.Repeat("x", MaxMarkerBytes+1),
	} {
		if _, err := NewDecoder(value); err == nil {
			t.Fatalf("accepted marker %q", value)
		}
	}
}

func TestEveryFragmentationBoundary(t *testing.T) {
	stream := []byte(
		"RLC1;control-test;cwd;L3RtcA==\n" +
			"RLC1;control-test;step;BUILD\n" +
			"RLC1;control-test;result;1000:7\n",
	)

	want := []Event{
		{
			Kind:      KindDirectory,
			Directory: "/tmp",
		},
		{
			Kind: KindStep,
			Step: "BUILD",
		},
		{
			Kind:     KindResult,
			Duration: time.Microsecond,
			ExitCode: 7,
		},
	}

	for size := 1; size <= len(stream); size++ {
		d := newTestDecoder(t)

		var got []Event

		emit := func(event Event) {
			got = append(got, event)
		}

		for offset := 0; offset < len(stream); {
			end := min(
				offset+size,
				len(stream),
			)

			d.Feed(stream[offset:end], emit)

			offset = end
		}

		d.Finish()

		if !reflect.DeepEqual(got, want) {
			t.Fatalf(
				"chunk size %d: %+v",
				size,
				got,
			)
		}

		if d.Stats() != (Stats{Accepted: 3}) {
			t.Fatalf(
				"chunk size %d: %+v",
				size,
				d.Stats(),
			)
		}
	}
}

func TestOversizedRecovery(t *testing.T) {
	d := newTestDecoder(t)

	oversized := []byte(
		strings.Repeat("x", MaxFrameBytes*100),
	)

	d.Feed(oversized, func(Event) {
		t.Fatal("oversized frame accepted")
	})

	if d.BufferedBytes() > MaxFrameBytes {
		t.Fatal("buffer limit exceeded")
	}

	var got []Event

	d.Feed(
		[]byte(
			"\nRLC1;control-test;step;RECOVERED\n",
		),
		func(event Event) {
			got = append(got, event)
		},
	)

	want := []Event{
		{
			Kind: KindStep,
			Step: "RECOVERED",
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("events = %+v", got)
	}

	if d.Stats() != (Stats{
		Accepted:  1,
		Rejected:  1,
		Oversized: 1,
	}) {
		t.Fatalf("stats = %+v", d.Stats())
	}
}

func TestIncompleteEOF(t *testing.T) {
	d := newTestDecoder(t)

	d.Feed(
		[]byte("RLC1;control-test;step;BUILD"),
		func(Event) {
			t.Fatal("incomplete frame accepted")
		},
	)

	d.Finish()

	if d.BufferedBytes() != 0 {
		t.Fatal("incomplete frame retained")
	}

	if d.Stats() != (Stats{
		Rejected:   1,
		Incomplete: 1,
	}) {
		t.Fatalf("stats = %+v", d.Stats())
	}
}

func TestInvalidFrameRecovery(t *testing.T) {
	d := newTestDecoder(t)

	var got []Event

	d.Feed(
		[]byte(
			"invalid\n"+
				"RLC1;other;step;BUILD\n"+
				"RLC1;control-test;step;OK\n",
		),
		func(event Event) {
			got = append(got, event)
		},
	)

	if len(got) != 1 || got[0].Step != "OK" {
		t.Fatalf("events = %+v", got)
	}

	if d.Stats() != (Stats{
		Accepted: 1,
		Rejected: 2,
	}) {
		t.Fatalf("stats = %+v", d.Stats())
	}
}

func FuzzDecoder(f *testing.F) {
	f.Add([]byte(
		"RLC1;control-test;step;BUILD\n",
	))

	f.Add([]byte(
		"RLC1;control-test;result;1000:7\n",
	))

	f.Add([]byte(
		"RLC1;control-test;cwd;L3RtcA==\n",
	))

	f.Add([]byte("\x00\x1b\x07\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		d := newTestDecoder(t)

		for _, c := range data {
			d.Feed([]byte{c}, nil)

			if d.BufferedBytes() > MaxFrameBytes {
				t.Fatal("buffer limit exceeded")
			}
		}

		d.Finish()

		if d.BufferedBytes() != 0 {
			t.Fatal("buffer not cleared")
		}
	})
}
