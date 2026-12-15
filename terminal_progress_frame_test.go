package rodlog

import "testing"

func TestProgressFrameIdentity(t *testing.T) {
	first := identifyProgressFrame("|■■  | 20% of 10 MiB\r\n", "20%\r\n", 58)
	next := identifyProgressFrame("|■■■ | 30% of 10 MiB\r\n", "30%\r\n", 58)
	if !next.replaces(first) { t.Fatal("consecutive frame not recognized") }
	if first.replaces(next) { t.Fatal("restart must preserve previous output") }
	if identifyProgressFrame("|■■■ | 30% of 20 MiB\r\n", "30%\r\n", 58).replaces(first) { t.Fatal("different download") }
	if identifyProgressFrame("|■■■ | 30% of 10 MiB\r\n", "30%\r\n", 40).replaces(first) { t.Fatal("resize must preserve output") }
	if identifyProgressFrame("|■■■ | 30% of 10 MiB\r\n", "30%\r\nextra\r\n", 58).kind != "" { t.Fatal("multiline frame unsafe") }
}
