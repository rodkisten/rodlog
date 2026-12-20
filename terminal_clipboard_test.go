package rodlog

import (
	"bytes"
	"testing"
)

func TestTerminalClipboardTransport(t *testing.T) {
	payload := []byte("\x1b]52;c;cGlwZSByZWNvdmVyeQ==\x07")
	for split := 0; split <= len(payload); split++ {
		stream := &TerminalStream{Marker: "clipboard-test", active: true}
		var out bytes.Buffer
		out.Write(stream.TransformChunk(payload[:split]))
		out.Write(stream.TransformChunk(payload[split:]))
		if !bytes.Equal(out.Bytes(), payload) {
			t.Fatalf("split %d: got %q, want %q", split, out.Bytes(), payload)
		}
	}
}
