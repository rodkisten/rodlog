package rodlog

import "testing"

func TestTerminalToolDetection(t *testing.T) {
	s := TerminalStream{}
	s.detectTerminalTool("+ arbitrary 1.0.0\n")
	if s.sectionTool != Tool("") { t.Fatal("ambiguous dependency detected") }
	s.detectTerminalTool("Scope: all 8 workspace projects\n")
	if s.sectionTool != PNPM { t.Fatal("pnpm not detected") }
	s.detectTerminalTool(" ⛅️ wrangler 4.161.0\n")
	// Leading whitespace is common in Wrangler banners.
	s.detectTerminalTool("⛅️ wrangler 4.161.0\n")
	if s.sectionTool != Tool("wrangler") { t.Fatal("wrangler not detected") }
	s.detectTerminalTool(" RUN  v5.1.0 /home/rod/code/jardim\n")
	if !s.sectionTests || s.sectionTool != Tool("") { t.Fatal("vitest not detected") }
	s.detectTerminalTool("$ echo hello\n")
	if s.sectionTests || s.sectionTool != Tool("") { t.Fatal("context not reset") }
}
