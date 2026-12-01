package main

import (
	"bytes"
	"reflect"
	"testing"
)

// FuzzStderrTail compares the circular buffer with a simple suffix oracle.
func FuzzStderrTail(f *testing.F) {
	f.Add([]byte{}, uint16(1))
	f.Add([]byte("first\nsecond\n"), uint16(3))
	f.Add(bytes.Repeat([]byte("line\n"), 20000), uint16(1024))
	f.Fuzz(func(t *testing.T, payload []byte, chunk uint16) {
		if len(payload) > 256*1024 {
			t.Skip("bound fuzz input")
		}
		size := int(chunk) + 1
		var tail stderrTail
		for offset := 0; offset < len(payload); offset += size {
			end := min(offset+size, len(payload))
			n, err := tail.Write(payload[offset:end])
			if err != nil || n != end-offset {
				t.Fatalf("invalid writer result: %d, %v", n, err)
			}
		}
		cut := max(0, len(payload)-stderrTailLimit)
		want := payload[cut:]
		if !bytes.Equal(tail.orderedBytes(), want) || tail.dropped != cut {
			t.Fatal("retained suffix differs from oracle")
		}
		partial := cut > 0 && payload[cut-1] != '\n'
		if tail.partial != partial {
			t.Fatal("incorrect truncation boundary")
		}
		if partial {
			if i := bytes.IndexByte(want, '\n'); i >= 0 {
				want = want[i+1:]
			} else {
				want = nil
			}
		}
		if !bytes.Equal(tail.completeLines(), want) {
			t.Fatal("complete lines differ from oracle")
		}
	})
}

// FuzzStderrCollector verifies that write boundaries do not affect classification.
func FuzzStderrCollector(f *testing.F) {
	f.Add([]byte("permission denied\ncat: /missing: No such file or directory"), uint16(3))
	f.Add([]byte{0xff, 0, '\n', '\r'}, uint16(1))
	f.Add(append(bytes.Repeat([]byte("x"), maxStderrLineBytes+1), []byte("\npermission denied")...), uint16(4096))
	f.Fuzz(func(t *testing.T, payload []byte, chunk uint16) {
		if len(payload) > 256*1024 {
			t.Skip("bound fuzz input")
		}
		whole := stderrDiagnostics{shell: "sh"}
		whole.write(payload)
		whole.finishLine()

		split := stderrDiagnostics{shell: "sh"}
		size := int(chunk) + 1
		for offset := 0; offset < len(payload); offset += size {
			split.write(payload[offset:min(offset+size, len(payload))])
		}
		split.finishLine()
		if !reflect.DeepEqual(whole.set.withStatus(7), split.set.withStatus(7)) {
			t.Fatal("classification depends on write boundaries")
		}
		if len(split.set.items) > maxShellDiagnostics || len(split.pending) > maxStderrLineBytes {
			t.Fatal("collector exceeded its retention limit")
		}
	})
}
