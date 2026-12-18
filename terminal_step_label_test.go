package rodlog

import "testing"

func TestTerminalStepLabel(t *testing.T) {
	cases := map[string]string{
		"=== BUILD ===\n":       "BUILD",
		"━━━ TYPECHECK ━━━\r\n": "TYPECHECK",
		"--- TESTS ---\n":       "TESTS",
		"─── DEPLOY ───\n":      "DEPLOY",
		"——— FORMAT ———\n":      "FORMAT",
		"normal output\n":       "",
		"=== ===\n":             "",
		"--- incomplete\n":      "",
	}

	for input, want := range cases {
		if got := terminalStepLabel(input); got != want {
			t.Errorf(
				"terminalStepLabel(%q) = %q; want %q",
				input, got, want,
			)
		}
	}
}
