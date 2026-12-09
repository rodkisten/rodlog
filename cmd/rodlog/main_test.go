package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestPipe(t *testing.T) {
	var out, errs bytes.Buffer
	status := run([]string{"--color=never"}, strings.NewReader("npm ERR! broken\n"), &out, &errs)
	if status != 0 || out.String() != "npm ERR! broken\n" {
		t.Fatalf("status=%d output=%q error=%q", status, out.String(), errs.String())
	}
}
func TestInvalidMode(t *testing.T) {
	var out, errs bytes.Buffer
	if run([]string{"--mode=invalid"}, strings.NewReader(""), &out, &errs) != 2 {
		t.Fatal("expected invalid mode")
	}
}
func TestExecExitCode(t *testing.T) {
	var out, errs bytes.Buffer
	code := run([]string{"exec", "--color=never", "--", "sh", "-c", "echo 'npm ERR! bad'; exit 7"}, strings.NewReader(""), &out, &errs)
	if code != 7 || !strings.Contains(out.String(), "npm ERR! bad") {
		t.Fatalf("code=%d out=%q err=%q", code, out.String(), errs.String())
	}
}

func TestDockerSeparatorFlag(t *testing.T) {
	input := "#7 [build 1/2] RUN echo hello\n#7 DONE 0.1s\n#8 [build 2/2] RUN echo world\n"
	var out, errs bytes.Buffer
	status := run([]string{"--tool=docker", "--color=always", "--docker-separator=++++"}, strings.NewReader(input), &out, &errs)
	if status != 0 || !strings.Contains(out.String(), "++++") {
		t.Fatalf("status=%d output=%q error=%q", status, out.String(), errs.String())
	}
}

func TestDockerSeparatorEnvironment(t *testing.T) {
	t.Setenv("RODLOG_DOCKER_SEPARATOR", "~~~~")
	input := "#7 [build 1/2] RUN echo hello\n#7 DONE 0.1s\n#8 [build 2/2] RUN echo world\n"
	var out, errs bytes.Buffer
	status := run([]string{"--tool=docker", "--color=always"}, strings.NewReader(input), &out, &errs)
	if status != 0 || !strings.Contains(out.String(), "~~~~") {
		t.Fatalf("status=%d output=%q error=%q", status, out.String(), errs.String())
	}
}

func TestDockerSeparatorFlagOverridesEnvironment(t *testing.T) {
	t.Setenv("RODLOG_DOCKER_SEPARATOR", "ENV-DIVIDER")
	input := "#7 [build 1/2] RUN echo hello\n#7 DONE 0.1s\n#8 [build 2/2] RUN echo world\n"
	var out, errs bytes.Buffer
	status := run([]string{"--tool=docker", "--color=always", "--docker-separator=FLAG-DIVIDER"}, strings.NewReader(input), &out, &errs)
	if status != 0 || !strings.Contains(out.String(), "FLAG-DIVIDER") || strings.Contains(out.String(), "ENV-DIVIDER") {
		t.Fatalf("status=%d output=%q error=%q", status, out.String(), errs.String())
	}
}

func TestThemesAndInitConfigSubcommands(t *testing.T) {
	var out, errs bytes.Buffer
	if code := run([]string{"themes"}, strings.NewReader(""), &out, &errs); code != 0 || !strings.Contains(out.String(), "tokyo-night") {
		t.Fatalf("themes subcommand failed: code=%d out=%q err=%q", code, out.String(), errs.String())
	}
	out.Reset()
	if code := run([]string{"init-config"}, strings.NewReader(""), &out, &errs); code != 0 || !strings.Contains(out.String(), "[highlight]") {
		t.Fatalf("init-config subcommand failed: code=%d out=%q err=%q", code, out.String(), errs.String())
	}
}

func TestColorAlwaysUsesTokyoNightOnNonTTY(t *testing.T) {
	input := "#7 [build 1/2] RUN pnpm install\n#7 0.1 Progress: resolved 9, reused 8, downloaded 1, added 9\n#7 0.2 Done in 0.2s\n"
	var out, errs bytes.Buffer
	status := run([]string{
		"--color=always",
		"--mode=transform",
		"--tool=auto",
		"--symbols=unicode",
	}, strings.NewReader(input), &out, &errs)
	if status != 0 {
		t.Fatalf("status=%d err=%q", status, errs.String())
	}
	got := out.String()
	for _, want := range []string{
		"187;154;247m",         // Tokyo Night semantic code/step, bold or plain.
		"122;162;247m",         // Tokyo Night semantic info.
		"\x1b[2m◷ 0.2s\x1b[0m", // Meaningful pnpm duration stays faint.
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("forced color missing %q from non-TTY output: %q", want, got)
		}
	}
}

func TestViewportColumnsEnvironmentFeedsResponsiveDivider(t *testing.T) {
	t.Setenv("COLUMNS", "50")
	var out, errs bytes.Buffer
	input := "src/a.ts(3,7): error TS2322: Type 'number' is not assignable to type 'string'.\n"
	status := run([]string{
		"--mode=transform",
		"--tool=typescript",
		"--color=always",
	}, strings.NewReader(input), &out, &errs)
	if status != 0 {
		t.Fatalf("status=%d err=%q", status, errs.String())
	}
	plain := strings.ReplaceAll(out.String(), "\r", "")
	plain = stripANSIForTest(plain)
	if !strings.Contains(plain, strings.Repeat("┄", 40)+"\n") {
		t.Fatalf("responsive 80%% divider missing from CLI output: %q", plain)
	}
}

func stripANSIForTest(input string) string {
	var out strings.Builder
	inEscape := false
	for i := 0; i < len(input); i++ {
		b := input[i]
		if !inEscape && b == 0x1b {
			inEscape = true
			continue
		}
		if inEscape {
			if (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') {
				inEscape = false
			}
			continue
		}
		out.WriteByte(b)
	}
	return out.String()
}

func TestLegacyDockerSeparatorColorConfigDoesNotCreateDefaultDivider(t *testing.T) {
	dir := t.TempDir()
	cfg := dir + "/rodlog.toml"
	if err := os.WriteFile(cfg, []byte(`
theme = "tokyo-night"

[docker.colors]
separator = "#7AA2F7"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	input := "#1 [build 1/2] RUN echo one\n#1 DONE 0.1s\n#2 [build 2/2] RUN echo two\n"
	status := run([]string{
		"--config", cfg,
		"--mode=transform",
		"--tool=docker",
		"--color=always",
	}, strings.NewReader(input), &out, &errs)
	if status != 0 {
		t.Fatalf("status=%d err=%q", status, errs.String())
	}
	plain := stripANSIForTest(out.String())
	if strings.Contains(plain, strings.Repeat("┄", 8)) {
		t.Fatalf("legacy separator color unexpectedly created a default divider: %q", plain)
	}
	for _, want := range []string{"●  DOCKER  STEP     STEP 1", "●  DOCKER  STEP     STEP 2", "├─", "╰─"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("timeline symbol %q missing: %q", want, plain)
		}
	}
}

func TestExplicitDockerDividerColorStylesExplicitSeparator(t *testing.T) {
	var out, errs bytes.Buffer
	input := "#1 [build 1/2] RUN echo one\n#1 DONE 0.1s\n#2 [build 2/2] RUN echo two\n"
	status := run([]string{
		"--mode=transform",
		"--tool=docker",
		"--color=always",
		"--docker-separator=++++",
		"--docker-divider-color=#AABBCC",
	}, strings.NewReader(input), &out, &errs)
	if status != 0 {
		t.Fatalf("status=%d err=%q", status, errs.String())
	}
	if !strings.Contains(out.String(), "++++") ||
		!strings.Contains(out.String(), "\x1b[38;2;170;187;204m") {
		t.Fatalf("explicit separator color override missing: %q", out.String())
	}
}
