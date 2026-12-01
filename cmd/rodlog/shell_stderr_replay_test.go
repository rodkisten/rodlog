package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestStderrReplayMatchesStreaming(t *testing.T) {
	const message = "permission denied"
	for _, payload := range []string{
		"",
		message,
		message + "\r\n",
		strings.Repeat("x", maxStderrLineBytes-len(message)) + message + "\n",
		strings.Repeat("x", maxStderrLineBytes-len(message)+1) + message + "\n",
		strings.Repeat("x", maxStderrLineBytes+1) + "\n" + message,
	} {
		collector := stderrDiagnostics{shell: "sh"}
		collector.write([]byte(payload))
		collector.finishLine()
		want := collector.set.withStatus(7)
		got := scanShellDiagnostics("sh", strings.NewReader(payload), 7)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("payload length %d: replay differs from streaming", len(payload))
		}
	}
}
