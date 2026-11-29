package diagnostics

import "testing"

func TestAnalyze(t *testing.T) {
	cases := []struct {
		shell, input, code, file string
		line, exit               int
	}{
		{"bash", "deploy.sh: line 42: ENV: unbound variable", "SH_UNBOUND_VARIABLE", "deploy.sh", 42, 1},
		{"zsh", "deploy.zsh:12: command not found: wranglr", "SH_COMMAND_NOT_FOUND", "deploy.zsh", 12, 127},
		{"sh", "deploy.sh: 7: tool: not found", "SH_COMMAND_NOT_FOUND", "deploy.sh", 7, 127},
		{"zsh", "zsh: _termius_si_precmd: function definition file not found", "SH_MISSING_FUNCTION", "", 0, 1},
		{"bash", "Killed", "SH_SIGKILL_POSSIBLE", "", 0, 137},
		{"sh", "unknown failure", "SH_UNKNOWN", "", 0, 1},
	}
	for _, c := range cases {
		t.Run(c.shell+"/"+c.code, func(t *testing.T) {
			d := Analyze(c.shell, c.input, c.exit)
			if d.Code != c.code || d.File != c.file || d.Line != c.line || d.ExitCode != c.exit {
				t.Fatalf("unexpected diagnostic: %+v", d)
			}
		})
	}
}
