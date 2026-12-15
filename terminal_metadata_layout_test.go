package rodlog

import "testing"

func TestTerminalMetadataPair(t *testing.T) {
	left := "\x1b[32m+ package\x1b[0m"
	right := "\x1b[34m1.2.3\x1b[0m"
	if got := terminalMetadataPair(left, right, 40, "\r\n"); got != left+"  "+right {
		t.Fatalf("wide layout: %q", got)
	}
	if got := terminalMetadataPair(left, right, 15, "\r\n"); got != left+"\r\n  "+right {
		t.Fatalf("narrow layout: %q", got)
	}
}
