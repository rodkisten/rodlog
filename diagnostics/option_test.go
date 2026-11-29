package diagnostics

import "testing"

func TestUnknownOption(t *testing.T) {
	for _, message := range []string{"error: unknown option 'verbsoe'", "unknown flag: --verbsoe", "invalid option -- x"} {
		d := Analyze("zsh", message, 129)
		if d.Code != "SH_UNKNOWN_OPTION" || d.Message != message {
			t.Fatalf("unexpected diagnostic: %+v", d)
		}
	}
}
