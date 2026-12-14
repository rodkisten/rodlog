package rodlog

import (
	"strings"
	"testing"
)

func TestTerminalTypeScriptDiagnostic(t *testing.T) {
	input := "apps/web/src/components/media/GardenVideo.tsx(128,17): error TS2322: Type 'string | undefined' is not assignable to type 'string'.\n"

	got, ok := terminalTypeScriptDiagnostic(
		input,
		SemanticColors{},
	)

	if !ok {
		t.Fatal("TypeScript diagnostic was not recognized")
	}

	plain := ansiPattern.ReplaceAllString(got, "")

	for _, expected := range []string{
		"TSC",
		"ERROR",
		"TS2322",
		"GardenVideo.tsx:128:17",
		"apps/web/src/components/media/",
		"Expected: string",
		"Received: string | undefined",
	} {
		if !strings.Contains(plain, expected) {
			t.Errorf("missing %q in %q", expected, plain)
		}
	}
}

func TestTerminalTypeScriptSummary(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Found 1 error in 1 file.\n", "1 error · 1 file"},
		{"Found 3 errors in 2 files.\n", "3 errors · 2 files"},
		{"Found 0 errors.\n", "0 errors"},
	}

	for _, tc := range cases {
		got, ok := terminalTypeScriptDiagnostic(
			tc.input,
			SemanticColors{},
		)

		if !ok {
			t.Fatalf("unrecognized summary: %q", tc.input)
		}

		plain := ansiPattern.ReplaceAllString(got, "")

		if !strings.Contains(plain, tc.want) {
			t.Errorf("expected %q in %q", tc.want, plain)
		}
	}
}

func TestTerminalTypeScriptFallback(t *testing.T) {
	for _, input := range []string{
		"$ tsc --noEmit\n",
		"ordinary application output\n",
		"{\"event\":\"typescript\"}\n",
		"error TS2322: incomplete",
		"\x1b[31merror TS2322: colored\x1b[0m\n",
	} {
		got, ok := terminalTypeScriptDiagnostic(
			input,
			SemanticColors{},
		)

		if ok || got != input {
			t.Errorf("unexpected transformation: %q", input)
		}
	}
}

func TestTerminalTypeScriptCRLF(t *testing.T) {
	input := "src/index.ts(2,4): error TS2304: Cannot find name 'foo'.\r\n"

	got, ok := terminalTypeScriptDiagnostic(
		input,
		SemanticColors{},
	)

	if !ok {
		t.Fatal("CRLF diagnostic not recognized")
	}

	if strings.Contains(
		strings.ReplaceAll(got, "\r\n", ""),
		"\n",
	) {
		t.Fatal("unexpected bare LF")
	}
}

func TestTerminalTypeScriptStream(t *testing.T) {
	input := "src/index.ts(2,4): error TS2322: Type 'number' is not assignable to type 'string'.\n"

	s := &TerminalStream{
		Width: func() int { return 58 },
	}

	got := string(s.transformOutput([]byte(input)))
	plain := ansiPattern.ReplaceAllString(got, "")

	if !strings.Contains(plain, "Expected: string") {
		t.Fatalf("semantic adapter not invoked: %q", plain)
	}

	raw := &TerminalStream{NoColor: true}

	if got := string(raw.transformOutput([]byte(input))); got != input {
		t.Fatal("NoColor must preserve original output")
	}
}
