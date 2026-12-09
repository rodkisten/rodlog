package rodlog

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestDockerBuildStepCards(t *testing.T) {
	input := "#9 [builder 1/3] FROM node:22\n#9 DONE 0.1s\n#12 [builder 2/3] RUN npm ci\n#12 [builder 2/3] RUN npm ci\n#12 DONE 2.3s\n"
	var output bytes.Buffer
	if err := New(Options{Mode: Enhance, Tool: Docker, Color: true}).Process(context.Background(), strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	plain := ansiPattern.ReplaceAllString(got, "")
	for _, expected := range []string{"●  DOCKER  STEP     STEP 1", "●  DOCKER  STEP     STEP 2", "FROM", "▶", "RUN", "DONE"} {
		if !strings.Contains(plain, expected) {
			t.Errorf("missing %q in %q", expected, plain)
		}
	}
	if strings.Contains(plain, "#9 [builder") {
		t.Errorf("raw header leaked: %q", plain)
	}
	if strings.Count(plain, "STEP 2") != 2 {
		t.Errorf("expected one STEP 2 header plus one status footer: %q", plain)
	}
	if !strings.Contains(ansiPattern.ReplaceAllString(got, ""), "#12 [builder 2/3] RUN npm ci") {
		t.Errorf("repeated header was silently dropped: %q", got)
	}
}

func TestDockerBuildStepCardsRaw(t *testing.T) {
	input := "#9 [builder 1/3] FROM node:22\n"
	for _, opts := range []Options{{Mode: Raw, Tool: Docker, Color: true}, {Mode: Enhance, Tool: Docker, Color: false}} {
		var output bytes.Buffer
		if err := New(opts).Process(context.Background(), strings.NewReader(input), &output); err != nil {
			t.Fatal(err)
		}
		if output.String() != input {
			t.Errorf("input changed: %q", output.String())
		}
	}
}

func TestDockerLegacyStepCards(t *testing.T) {
	got, ok := newDockerBuildSteps().format("Step 2/5 : RUN echo hello\n")
	if !ok || !strings.Contains(got, "STEP 1") || !strings.Contains(got, "RUN") {
		t.Fatalf("legacy header: %q", got)
	}
}

func TestDockerStepStatusMapping(t *testing.T) {
	steps := newDockerBuildSteps()
	steps.format("#23 [builder 1/2] RUN npm ci\n")
	got, ok := steps.format("#23 DONE 4.2s\n")
	if !ok || !strings.Contains(got, "STEP 1") || !strings.Contains(got, "DONE") || !strings.Contains(got, "4.2s") {
		t.Fatalf("status not mapped to step: %q", got)
	}
	if _, ok := steps.format("#99 DONE 1.0s\n"); ok {
		t.Fatal("unknown step status must preserve original output")
	}
}

func TestDockerBuildStatusError(t *testing.T) {
	steps := newDockerBuildSteps()
	steps.format("#5 [build 2/3] RUN false\n")
	got, ok := steps.format("#5 ERROR 0.5s\n")
	if !ok || !strings.Contains(got, "STEP 1") || !strings.Contains(got, "ERROR") || !strings.Contains(got, "0.5s") {
		t.Fatalf("error status lost: %q", got)
	}
}

func TestDockerCustomSeparator(t *testing.T) {
	input := "#1 [build 1/2] RUN echo hello\n#1 DONE 0.1s\n#2 [build 2/2] RUN echo world\n"
	var output bytes.Buffer
	engine := New(Options{Mode: Enhance, Tool: Docker, Color: true, DockerSeparator: "===="})
	if err := engine.Process(context.Background(), strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(output.String(), "")
	if strings.Count(plain, "====") != 1 || strings.Contains(plain, "────") {
		t.Fatalf("custom divider must appear exactly once between top-level steps: %q", plain)
	}
}

func TestDockerBuildKitAutoDetection(t *testing.T) {
	for _, line := range []string{
		"#7 [build 1/2] RUN npm ci\n",
		"#7 DONE 2.1s\n",
		"Step 1/3 : FROM node:22\n",
	} {
		if got := Detect(line); got != Docker {
			t.Errorf("Detect(%q) = %q, want docker", line, got)
		}
	}
	var output bytes.Buffer
	input := "#7 [build 1/2] RUN npm ci\n#7 DONE 2.1s\n"
	if err := New(Options{Mode: Enhance, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "STEP 1") || !strings.Contains(output.String(), "DONE") {
		t.Fatalf("automatic BuildKit cards missing: %q", output.String())
	}
}

func TestDockerAutoDetectionDoesNotCaptureOtherLogs(t *testing.T) {
	for _, line := range []string{
		"#7 [build 1/2] unrelated event\n",
		"#7 [build 1/2] completed arbitrary task\n",
		"ordinary application output\n",
	} {
		if got := Detect(line); got == Docker {
			t.Errorf("false Docker detection for %q", line)
		}
	}
}

func TestDockerBuildKitInterleavedStatuses(t *testing.T) {
	steps := newDockerBuildSteps()
	steps.format("#18 [build 1/3] FROM node:22\n")
	steps.format("#4 [build 2/3] RUN npm ci\n")
	first, okFirst := steps.format("#4 CACHED\n")
	second, okSecond := steps.format("#18 DONE 0.1s\n")
	if !okFirst || !okSecond || !strings.Contains(first, "STEP 2") || !strings.Contains(first, "CACHED") || !strings.Contains(second, "STEP 1") {
		t.Fatalf("interleaved status mismatch: first=%q second=%q", first, second)
	}
}

func TestDockerCustomColors(t *testing.T) {
	steps := newDockerBuildSteps()
	steps.colors = mergeDockerColors(steps.colors, DockerColors{
		BadgeBackground: "48;2;12;34;56",
		BadgeText:       "38;2;200;210;220",
		Done:            "38;2;1;2;3",
		Separator:       "38;2;4;5;6",
	})
	steps.opts.DockerDividerColor = "38;2;4;5;6"
	steps.separator = "===="
	header, ok := steps.format("#8 [build 1/2] RUN echo hello\n")
	if !ok || !strings.Contains(ansiPattern.ReplaceAllString(header, ""), "STEP 1") {
		t.Fatalf("timeline header missing: %q", header)
	}
	status, ok := steps.format("#8 DONE 1.2s\n")
	if !ok || !strings.Contains(status, "\x1b[38;2;1;2;3m") {
		t.Fatalf("custom status color missing: %q", status)
	}
	second, ok := steps.format("#9 [build 2/2] RUN echo world\n")
	if !ok || !strings.Contains(second, "====") || !strings.Contains(second, "\x1b[38;2;4;5;6m") {
		t.Fatalf("custom separator/color missing between top-level steps: %q", second)
	}
}

func TestColorSGR(t *testing.T) {
	cases := []struct {
		value      string
		background bool
		want       string
	}{
		{"#A78BFA", false, "38;2;167;139;250"},
		{"#0c2238", true, "48;2;12;34;56"},
		{"32", false, "32"},
	}
	for _, tc := range cases {
		got, err := ColorSGR(tc.value, tc.background)
		if err != nil || got != tc.want {
			t.Errorf("ColorSGR(%q) = %q, %v; want %q", tc.value, got, err, tc.want)
		}
	}
	for _, invalid := range []string{"#fff", "#xyzxyz", "red", "31m\\x1b[2J", ""} {
		if _, err := ColorSGR(invalid, false); err == nil {
			t.Errorf("expected invalid color %q to fail", invalid)
		}
	}
}

func TestParseDockerColors(t *testing.T) {
	got, err := ParseDockerColors(DockerColors{BadgeBackground: "#0C2238", Done: "#4ADE80"})
	if err != nil {
		t.Fatal(err)
	}
	if got.BadgeBackground != "48;2;12;34;56" || got.Done != "38;2;74;222;128" || got.Cached != "2" {
		t.Fatalf("incorrect palette merge: %+v", got)
	}
	if _, err := ParseDockerColors(DockerColors{Error: "not-a-color"}); err == nil {
		t.Fatal("invalid theme color was accepted")
	}
}

func TestEngineDockerHexColors(t *testing.T) {
	input := "#8 [build 1/2] RUN echo hello\n#8 DONE 1.2s\n#9 [build 2/2] RUN echo world\n"
	var output bytes.Buffer
	engine := New(Options{
		Mode:  Enhance,
		Tool:  Docker,
		Color: true,
		DockerColors: DockerColors{
			BadgeBackground: "#0C2238",
			BadgeText:       "#E8EAF0",
			Done:            "#4ADE80",
			Separator:       "#A78BFA",
		},
	})
	if err := engine.Process(context.Background(), strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "\x1b[38;2;167;139;250m") {
		t.Fatalf("legacy Docker separator palette must not tint responsive divider: %q", output.String())
	}
	if !strings.Contains(output.String(), "\x1b[38;2;74;222;128m") {
		t.Errorf("missing configured DONE color in %q", output.String())
	}
	plain := ansiPattern.ReplaceAllString(output.String(), "")
	if strings.Contains(plain, strings.Repeat("┄", 8)) {
		t.Fatalf("default timeline unexpectedly rendered a horizontal separator: %q", plain)
	}
}

func TestDockerNestedBuildKitOutput(t *testing.T) {
	input := "#1 [internal] load build definition from Dockerfile\n#1 transferring dockerfile: 615B done\n#2 [internal] load metadata for docker.io/library/node:22-alpine\n#3 [internal] load .dockerignore\n#3 transferring context: 2B done\n#4 [1/4] FROM docker.io/library/node:22-alpine\n#5 [2/4] WORKDIR /app\n#6 [3/4] COPY package.json package-lock.json ./\n#7 [4/4] RUN npm ci\n#7 0.3 npm ERR! code ERESOLVE\nSTEP 4  ERROR: process \"/bin/sh -c npm ci\" did not complete successfully: exit code: 1\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Enhance, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, expected := range []string{"STEP 1", "load build definition", "├─  1.1", "transferring dockerfile: 615B done", "load metadata", "load .dockerignore", "├─  3.1", "transferring context: 2B done", "STEP 7", "├─  7.1", "npm ERR! code ERESOLVE", "ERROR    STEP 4", "exit code: 1"} {
		if !strings.Contains(plain, expected) {
			t.Errorf("missing %q in output: %s", expected, plain)
		}
	}
}

func TestDockerInterleavedNestedOutput(t *testing.T) {
	s := newDockerBuildSteps()
	s.format("#8 [build 1/2] RUN echo hello\n")
	s.format("#9 [build 2/2] RUN echo world\n")
	got, ok := s.format("#8 0.2 hello\n")
	if !ok || !strings.Contains(got, "1.1") || !strings.Contains(got, "0.2s") {
		t.Fatalf("nested step association: %q", got)
	}
}

func TestDockerNestedPNPMAndTypeScriptTools(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 7/9] RUN pnpm --filter @rodsandbox/runtime-agent... install --frozen-lockfile --ignore-scripts",
		"#14 1.512 Lockfile is up to date, resolution step is skipped",
		"#14 2.616 Progress: resolved 946, reused 0, downloaded 70, added 60",
		"#14 6.190 WARN 10 deprecated subdependencies found",
		"#14 12.48 Done in 11.5s",
		"#14 DONE 14.7s",
		"#17 [build 9/9] RUN pnpm --filter @rodsandbox/runtime-agent build",
		"#17 0.503 > @rodsandbox/runtime-agent@0.1.0 build /source/packages/runtime-agent",
		"#17 0.503 > tsc -p tsconfig.json",
		"#17 0.800 packages/runtime-agent/src/index.ts(12,7): error TS2322: Type 'number' is not assignable to type 'string'.",
		"#17 ERROR 1.0s",
	}, "\n") + "\n"
	var out bytes.Buffer
	opts := Options{Mode: Transform, Tool: Auto, Color: true, Detail: DetailCompact}
	if err := New(opts).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, want := range []string{
		"STEP 1", "pnpm", "@rodsandbox/runtime-agent",
		"install · frozen-lockfile · ignore-scripts",
		"resolved", "946", "downloaded", "0", "70", "946", "added",
		"lockfile", "unchanged", "deprecated", "10 dependencies", "11.5s",
		"STEP 2", "◆ tsc", "ERROR", "TS2322", "Expected:", "Received:",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in nested Docker output:\n%s", want, plain)
		}
	}
}

func TestDetectDockerRunToolUsesShellAST(t *testing.T) {
	for _, tc := range []struct {
		command string
		want    Tool
	}{
		{"RUN pnpm --filter app install --frozen-lockfile", PNPM},
		{"RUN corepack pnpm install", PNPM},
		{"RUN pnpm exec tsc --noEmit", TypeScript},
		{"RUN echo ok && pnpm install", PNPM},
		{"COPY package.json ./", Generic},
	} {
		if got := detectDockerRunTool(tc.command); got != tc.want {
			t.Errorf("detectDockerRunTool(%q)=%s want %s", tc.command, got, tc.want)
		}
	}
}

func TestDockerNestedSymbolsRespectASCII(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 1/1] RUN pnpm install",
		"#14 1.0 Progress: resolved 1, reused 0, downloaded 0, added 0",
		"#14 1.1 Progress: resolved 9, reused 8, downloaded 1, added 9",
		"#14 1.2 Done in 1.1s",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true, ASCIISymbols: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, forbidden := range []string{"◆", "╰", "│", "✓", "⚠"} {
		if strings.Contains(plain, forbidden) {
			t.Fatalf("unicode symbol %q leaked in ASCII mode: %q", forbidden, plain)
		}
	}
	for _, want := range []string{"o  DOCKER  STEP     STEP 1", "workspace", "install", "resolved", "1", "9", "pnpm", "1.1s"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing ASCII pnpm state %q in %q", want, plain)
		}
	}
}

func TestDockerDefaultTimelineUsesNodesInsteadOfHorizontalSeparators(t *testing.T) {
	input := strings.Join([]string{
		"#1 [build 1/2] RUN echo one",
		"#1 0.1 child one",
		"#1 DONE 0.2s",
		"#2 [build 2/2] RUN echo two",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	if strings.Contains(plain, strings.Repeat("┄", 8)) {
		t.Fatalf("default Docker timeline must not use horizontal divider:\n%s", plain)
	}
	for _, want := range []string{"●  DOCKER  STEP     STEP 1", "│", "├─", "▶", "╰─", "●  DOCKER  STEP     STEP 2"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("timeline symbol %q missing:\n%s", want, plain)
		}
	}
}

func TestDockerCustomSeparatorStillOverridesTimelineSpacing(t *testing.T) {
	input := "#1 [build 1/2] RUN echo one\n#1 DONE 0.1s\n#2 [build 2/2] RUN echo two\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Docker, Color: true, DockerSeparator: "===="}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	if strings.Count(plain, "====") != 1 {
		t.Fatalf("explicit custom separator must remain supported:\n%s", plain)
	}
}

func TestDockerDurationsAreAlwaysDimmed(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 1/1] RUN pnpm install",
		"#14 0.146 Progress: resolved 1, reused 0, downloaded 1, added 1",
		"#14 0.2 Done in 0.2s",
		"#14 DONE 14.7s",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	for _, duration := range []string{"0.2s", "14.7s"} {
		if !strings.Contains(raw, "\x1b[2m◷ "+duration+"\x1b[0m") {
			t.Fatalf("duration %q is not clocked and faint:\n%q", duration, raw)
		}
	}
	if strings.Contains(ansiPattern.ReplaceAllString(raw, ""), "0.146s") {
		t.Fatalf("snapshot elapsed time should be collapsed out of pnpm state:\n%s", ansiPattern.ReplaceAllString(raw, ""))
	}
}

func TestDockerNestedLayoutIsCompactAndDepthBounded(t *testing.T) {
	input := strings.Join([]string{
		"#17 [build 1/1] RUN pnpm build",
		"#17 0.503 > tsc -p tsconfig.json",
		"#17 0.800 src/index.ts(12,7): error TS2322: Type 'number' is not assignable to type 'string'.",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true, Detail: DetailCompact}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, want := range []string{"├─  1.1", "◆ tsc", "├─  1.2", "TS2322"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing compact nested fragment %q:\n%s", want, plain)
		}
	}
	if strings.Contains(plain, "STEP 1.1") || strings.Contains(plain, "│  │") {
		t.Fatalf("nested layout exceeded visual hierarchy:\n%s", plain)
	}
	if strings.Count(plain, "pnpm") > 3 {
		t.Fatalf("pnpm tool label duplicated inside nested body:\n%s", plain)
	}
}

func TestDockerTimelineDoesNotRepeatBaseTool(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 1/1] RUN pnpm install",
		"#14 0.1 Progress: resolved 1, reused 0, downloaded 0, added 0",
		"#14 0.2 Progress: resolved 9, reused 8, downloaded 1, added 9",
		"#14 0.3 Done in 0.2s",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	if strings.Count(plain, "Progress: resolved") != 0 {
		t.Fatalf("raw pnpm snapshots leaked into state summary:\n%s", plain)
	}
	if strings.Count(plain, "resolved") != 1 {
		t.Fatalf("pnpm resolved state should render once:\n%s", plain)
	}
	if strings.Contains(plain, "◆ pnpm  ◆ pnpm") {
		t.Fatalf("duplicated pnpm marker:\n%s", plain)
	}
}

func TestDockerTimelineUsesCanonicalTypeScriptRenderer(t *testing.T) {
	input := "#17 [build 1/1] RUN pnpm build\n#17 0.5 > tsc -p tsconfig.json\n#17 0.8 src/index.ts(12,7): error TS2322: Type 'number' is not assignable to type 'string'.\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true, Detail: DetailCompact}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	plain := ansiPattern.ReplaceAllString(raw, "")
	for _, want := range []string{"◆ tsc", "ERROR", "[TS2322]", "src/index.ts:12:7", "Expected:", "Received:"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing canonical TypeScript fragment %q:\n%s", want, plain)
		}
	}
	if !strings.Contains(raw, "\x1b[7;") && !strings.Contains(raw, "\x1b[1;7;") {
		t.Fatalf("canonical diagnostic severity badge was not rendered: %q", raw)
	}
}

func TestDockerNestedStructuredTypeScriptDiagnosticUsesCanonicalRenderer(t *testing.T) {
	input := strings.Join([]string{
		"#17 [build 1/1] RUN pnpm build",
		"#17 0.5 > tsc -p tsconfig.json",
		`#17 0.8 {"tool":"typescript","level":"error","code":"TS2322","file":"src/a.ts","line":4,"column":7,"message":"Type 'number' is not assignable to type 'string'.","related":[{"tool":"typescript","level":"info","file":"src/types.ts","line":1,"column":1,"message":"Expected type declared here","signature":"type UserId = string","signature_focus":"string","signature_focus_label":"expected here"}]}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true, Detail: DetailCompact}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, want := range []string{"[TS2322]", "Expected type", "type UserId = string", "expected here"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("structured TypeScript data lost inside Docker, missing %q:\n%s", want, plain)
		}
	}
}

func TestDockerNestedPNPMPreservesSemanticColors(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 1/1] RUN pnpm install",
		"#14 0.1 Progress: resolved 1, reused 0, downloaded 0, added 0",
		"#14 0.2 Progress: resolved 946, reused 12, downloaded 34, added 56",
		"#14 0.3 Done in 0.2s",
	}, "\n") + "\n"
	var out bytes.Buffer
	opts := Options{
		Mode:  Transform,
		Tool:  Auto,
		Color: true,
		SemanticColors: SemanticColors{
			Info:    "38;2;10;20;30",
			Success: "38;2;40;50;60",
			Muted:   "38;2;70;80;90",
			Code:    "38;2;100;110;120",
		},
	}
	if err := New(opts).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	plain := ansiPattern.ReplaceAllString(raw, "")
	for _, want := range []string{
		"workspace", "install",
		"resolved", "1 → 946",
		"reused", "0 → 12",
		"downloaded", "0 → 34",
		"added", "0 → 56",
		"pnpm", "0.2s",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("nested pnpm state %q missing:\n%s", want, plain)
		}
	}
	for _, color := range []string{
		"\x1b[38;2;10;20;30m",
		"\x1b[38;2;40;50;60m",
		"\x1b[38;2;70;80;90m",
	} {
		if !strings.Contains(raw, color) {
			t.Fatalf("nested pnpm semantic color %q missing:\n%q", color, raw)
		}
	}
}

func TestDockerNestedANSIWrapPreservesHyperlinksAndColors(t *testing.T) {
	rendered := "\x1b[36mhello\x1b[0m \x1b]8;;https://example.com\x1b\\example-link\x1b]8;;\x1b\\"
	got := renderDockerNestedStep(1, 1, "0.1", PNPM, PNPM, rendered, Options{Color: true})
	if !strings.Contains(got, "\x1b[36mhello\x1b[0m") {
		t.Fatalf("ANSI color was stripped: %q", got)
	}
	if !strings.Contains(got, "\x1b]8;;https://example.com\x1b\\") {
		t.Fatalf("OSC8 hyperlink was stripped: %q", got)
	}
}

func TestDockerDetectsRodlogTypeScriptTransportAsNestedTool(t *testing.T) {
	if got := detectDockerRunTool("RUN rodlog tsc --transport=jsonl -p tsconfig.json"); got != TypeScript {
		t.Fatalf("detectDockerRunTool transport=%s want typescript", got)
	}
	structured := `{"tool":"typescript","level":"error","code":"TS2344","message":"Type does not satisfy the constraint.","file":"src/a.ts","line":2,"column":3}`
	if got := detectNestedDockerTool(structured); got != TypeScript {
		t.Fatalf("structured nested tool=%s want typescript", got)
	}
}

func TestDockerTypeScriptTransportPreservesEnrichedRelatedData(t *testing.T) {
	input := strings.Join([]string{
		"#20 [build 1/1] RUN rodlog tsc --transport=jsonl -p tsconfig.json",
		`#20 0.2 {"tool":"typescript","level":"error","code":"TS2344","file":"src/errors-generics.ts","line":7,"column":27,"message":"Type '{ name: string; }' does not satisfy the constraint '{ id: string; }'.","related":[{"tool":"typescript","level":"info","file":"src/errors-generics.ts","line":3,"column":1,"message":"Generic constraint declared here","signature":"type WithId<T extends { id: string }>","signature_focus":"T extends { id: string }","signature_focus_label":"type argument 1 must satisfy this constraint"}]}`,
		"#20 ERROR 0.3s",
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true, Detail: DetailNormal}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, want := range []string{
		"STEP 1", "tsc", "[TS2344]", "Generic constraint",
		"type WithId<T extends { id: string }>", "type argument 1 must satisfy this constraint",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("transport lost %q:\n%s", want, plain)
		}
	}
}

func TestDockerNestedDiagnosticEmbedsCanonicalInterfaceUnmodified(t *testing.T) {
	before, after := 1, 1
	d := &Diagnostic{
		Tool:          TypeScript,
		Level:         Error,
		Code:          "TS2322",
		File:          "src/a.ts",
		DisplayFile:   "src/a.ts",
		Line:          42,
		Column:        15,
		Message:       "Type 'number' is not assignable to type 'string'.",
		ContextBefore: &before,
		ContextAfter:  &after,
		SourceLines: []string{
			"const before: string = \"ok\";",
			"const target: string = 123;",
			"const after: boolean = true;",
		},
		Spans: []DiagnosticSpan{{
			File: "src/a.ts", Line: 42, Column: 24, EndColumn: 27, Primary: true,
		}},
		Fixes: []DiagnosticFix{{
			Description: "Change value to a string",
			FixName:     "fixture-safe-fix",
			Changes: []DiagnosticTextChange{{
				File: "src/a.ts", DisplayFile: "src/a.ts",
				Line: 42, Column: 24, OldText: "123", NewText: "\"123\"",
			}},
		}},
		Related: []*Diagnostic{{
			Tool: TypeScript, Level: Info,
			File: "src/types.ts", DisplayFile: "src/types.ts",
			Line: 3, Column: 1, Message: "Expected type declared here",
			Signature:           "type Label = string",
			SignatureFocus:      "string",
			SignatureFocusLabel: "assignment expects this type",
		}},
	}
	opts := Options{
		Mode:           Transform,
		Color:          true,
		Detail:         DetailNormal,
		SyntaxTheme:    SyntaxTheme{Style: "monokai", Profile: "truecolor"},
		SemanticColors: SemanticColors{Error: "38;2;247;118;142"},
	}
	canonical := strings.TrimRight(string(renderLinkedDiagnostic(d, opts)), "\r\n")
	nested := renderDockerNestedDiagnostic(2, 3, "0.800", TypeScript, PNPM, d, opts)

	if !strings.Contains(nested, canonical) {
		t.Fatalf("Docker changed canonical diagnostic bytes:\nCANONICAL:\n%q\nNESTED:\n%q", canonical, nested)
	}
	plain := ansiPattern.ReplaceAllString(nested, "")
	for _, want := range []string{
		"├─", "2.3", "0.800s", "◆ tsc",
		strings.Repeat("┄", responsiveDividerWidth(Options{})),
		"ERROR", "✖", "[TS2322]",
		"41 |", "42 |", "43 |",
		"Quick fix: Change value to a string",
		"src/types.ts",
		"Expected type",
	} {
		if !strings.Contains(strings.ToLower(plain), strings.ToLower(want)) {
			t.Fatalf("nested canonical interface missing %q:\n%s", want, plain)
		}
	}
}

func TestDockerStructuredTransportKeepsSourceFrameFixesAndRelatedInterface(t *testing.T) {
	input := strings.Join([]string{
		"#17 [build 1/1] RUN pnpm build",
		"#17 0.5 > rodlog tsc --transport=jsonl -p tsconfig.json",
		`#17 0.8 {"tool":"typescript","level":"error","code":"TS2322","file":"src/a.ts","display_file":"src/a.ts","line":42,"column":15,"message":"Type 'number' is not assignable to type 'string'.","context_before":1,"context_after":1,"source_lines":["const before: string = \"ok\";","const target: string = 123;","const after: boolean = true;"],"spans":[{"file":"src/a.ts","line":42,"column":24,"end_column":27,"primary":true}],"fixes":[{"description":"Change value to a string","fix_name":"fixture-safe-fix","changes":[{"file":"src/a.ts","display_file":"src/a.ts","line":42,"column":24,"old_text":"123","new_text":"\"123\""}]}],"related":[{"tool":"typescript","level":"info","file":"src/types.ts","display_file":"src/types.ts","line":3,"column":1,"message":"Expected type declared here","signature":"type Label = string","signature_focus":"string","signature_focus_label":"assignment expects this type"}]}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	opts := Options{
		Mode: Transform, Tool: Auto, Color: true, Detail: DetailNormal,
		SyntaxTheme: SyntaxTheme{Style: "monokai", Profile: "truecolor"},
	}
	if err := New(opts).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	plain := ansiPattern.ReplaceAllString(raw, "")

	for _, want := range []string{
		"STEP 1", "├─  1.2", "◆ tsc",
		strings.Repeat("┄", responsiveDividerWidth(Options{})), "ERROR", "✖", "[TS2322]",
		"41 |", "42 |", "43 |",
		"Quick fix: Change value to a string",
		"Expected type", "type Label = string", "assignment expects this type",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("Docker structured transport lost canonical fragment %q:\n%s", want, plain)
		}
	}

	// Context must keep syntax colors while faint; focus must stay emphasized.
	if strings.Count(raw, "\x1b[2m") < 2 {
		t.Fatalf("Docker source context lost faint styling: %q", raw)
	}
	if !strings.Contains(raw, "\x1b[1m") {
		t.Fatalf("Docker focus line lost emphasis: %q", raw)
	}
	if !strings.Contains(raw, "\x1b[38;2;") {
		t.Fatalf("Docker source frame lost syntax token colors: %q", raw)
	}
}

func TestDockerNestedDiagnosticDoesNotPrefixCanonicalRowsWithTreePipes(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322",
		File: "src/a.ts", Line: 1, Column: 7,
		Message: "Type 'number' is not assignable to type 'string'.",
	}
	opts := Options{Mode: Transform, Color: true}
	nested := ansiPattern.ReplaceAllString(
		renderDockerNestedDiagnostic(1, 2, "0.8", TypeScript, PNPM, d, opts),
		"",
	)
	lines := strings.Split(nested, "\n")
	separator := strings.Repeat("┄", responsiveDividerWidth(Options{}))
	for _, line := range lines {
		if strings.Contains(line, separator) && strings.Contains(line, "│") {
			t.Fatalf("Docker tree prefix leaked into canonical separator: %q", line)
		}
		if strings.Contains(line, "ERROR") && strings.HasPrefix(strings.TrimSpace(line), "│") {
			t.Fatalf("Docker tree prefix leaked into canonical header: %q", line)
		}
	}
}

func TestDockerPNPMStateMachineRendersCompactInstallCard(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 7/9] RUN pnpm --filter @rodsandbox/runtime-agent... install --frozen-lockfile --ignore-scripts",
		"#14 0.146 ! Corepack is about to download https://registry.npmjs.org/pnpm/-/pnpm-8.15.9.tgz",
		"#14 1.433 (node:1) [DEP0169] DeprecationWarning: url.parse() behavior is not standardized",
		"#14 1.512 Lockfile is up to date, resolution step is skipped",
		"#14 1.614 Progress: resolved 1, reused 0, downloaded 0, added 0",
		"#14 2.616 Progress: resolved 946, reused 0, downloaded 70, added 60",
		"#14 11.89 Progress: resolved 946, reused 946, downloaded 946, added 946, done",
		"#14 6.190 WARN 10 deprecated subdependencies found",
		"#14 12.48 Done in 11.5s",
		"#14 DONE 14.7s",
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")

	for _, want := range []string{
		"@rodsandbox/runtime-agent",
		"install · frozen-lockfile · ignore-scripts",
		"corepack", "pnpm 8.15.9",
		"resolved", "1 → 946",
		"reused", "0 → 946",
		"downloaded", "0 → 946",
		"added", "0 → 946",
		"lockfile", "unchanged",
		"deprecated", "10 dependencies",
		"node", "DEP0169",
		"pnpm", "11.5s",
		"STEP 1", "DONE", "14.7s",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("compact pnpm card missing %q:\n%s", want, plain)
		}
	}

	for _, noisy := range []string{
		"Progress: resolved",
		"Corepack is about to download",
		"Lockfile is up to date, resolution step is skipped",
		"deprecated subdependencies found",
	} {
		if strings.Contains(plain, noisy) {
			t.Fatalf("raw pnpm chatter leaked %q:\n%s", noisy, plain)
		}
	}
}

func TestDockerPNPMStateFlushesBeforeStepError(t *testing.T) {
	input := strings.Join([]string{
		"#14 [build 1/1] RUN pnpm install --frozen-lockfile",
		"#14 0.1 Progress: resolved 1, reused 0, downloaded 0, added 0",
		"#14 0.2 Progress: resolved 50, reused 25, downloaded 10, added 20",
		"#14 ERROR 0.4s",
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := New(Options{Mode: Transform, Tool: Auto, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	summary := strings.Index(plain, "resolved")
	failure := strings.LastIndex(plain, "STEP 1   DOCKER  ERROR")
	if summary < 0 || failure < 0 || summary > failure {
		t.Fatalf("pnpm state must flush before Docker error footer:\n%s", plain)
	}
}

func TestDockerRunCommandUsesASTSemanticSyntaxHighlighting(t *testing.T) {
	input := strings.Join([]string{
		"#17 [build 1/1] RUN pnpm --filter @rodsandbox/runtime-agent build && pnpm --filter @rodsandbox/runtime-agent deploy --prod /bundle",
		"#17 DONE 1.2s",
	}, "\n") + "\n"

	opts := Options{
		Mode:  Transform,
		Tool:  Auto,
		Color: true,
		SemanticColors: SemanticColors{
			Info:    "38;2;10;20;30",
			Success: "38;2;40;50;60",
			Code:    "38;2;70;80;90",
		},
	}
	var out bytes.Buffer
	if err := New(opts).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}

	raw := out.String()
	plain := ansiPattern.ReplaceAllString(raw, "")
	for _, want := range []string{
		" RUN ",
		"pnpm --filter @rodsandbox/runtime-agent build",
		"pnpm --filter @rodsandbox/runtime-agent deploy",
		"--prod",
		"/bundle",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("AST command rendering lost %q:\n%s", want, plain)
		}
	}
	for _, want := range []string{
		"\x1b[1;38;2;10;20;30mpnpm\x1b[0m",
		"\x1b[1;38;2;40;50;60mbuild\x1b[0m",
		"\x1b[38;2;70;80;90m--filter\x1b[0m",
		"\x1b[1;38;2;70;80;90m&&\x1b[0m",
		"\x1b[1;38;2;40;50;60mdeploy\x1b[0m",
	} {
		if !strings.Contains(raw, want) {
			t.Fatalf("AST shell semantic color missing %q:\n%q", want, raw)
		}
	}
	if !strings.Contains(raw, "\x1b[1;7;38;2;10;20;30m RUN \x1b[0m") {
		t.Fatalf("RUN badge is not visually distinct:\n%q", raw)
	}
	if strings.Contains(raw, "\x1b[2;"+commandSurfaceBackground+"m") {
		t.Fatalf("unexpected command surface background:\n%q", raw)
	}
	if strings.Contains(plain, "-\n-prod") {
		t.Fatalf("responsive wrapping split a long flag token:\n%s", plain)
	}
}

func TestDockerRunCommandTreeFollowsShellASTBoundaries(t *testing.T) {
	input := "#17 [build 1/1] RUN pnpm --filter @rodsandbox/runtime-agent build && pnpm --filter @rodsandbox/runtime-agent deploy --prod /bundle\n"
	var out bytes.Buffer
	opts := Options{
		Mode:          Transform,
		Tool:          Auto,
		Color:         true,
		ViewportWidth: 58,
		SemanticColors: SemanticColors{
			Info:    "38;2;122;162;247",
			Success: "38;2;158;206;106",
			Code:    "38;2;187;154;247",
		},
	}
	if err := New(opts).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}

	plain := ansiPattern.ReplaceAllString(out.String(), "")
	for _, want := range []string{
		"├─ ▶  RUN ",
		"│  ├─ $ pnpm --filter",
		"│  ╰─ && pnpm --filter",
		"--prod /bundle",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("AST command tree missing %q:\n%s", want, plain)
		}
	}
	for _, forbidden := range []string{"├─ ↳", "╰─ ↳", "\n   ├─ ↳ --prod", "\n   ╰─ ↳ --prod"} {
		if strings.Contains(plain, forbidden) {
			t.Fatalf("responsive wrapping invented a fake command node %q:\n%s", forbidden, plain)
		}
	}
}

func TestShellExecutionPlanKeepsFlagsWithOwningCommand(t *testing.T) {
	source := "pnpm --filter @rodsandbox/runtime-agent build && pnpm --filter @rodsandbox/runtime-agent deploy --prod /bundle"
	plan, err := shellExecutionPlan(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 2 {
		t.Fatalf("plan=%+v want exactly two command nodes", plan)
	}
	if plan[0].Connector != "" || plan[0].Source != "pnpm --filter @rodsandbox/runtime-agent build" {
		t.Fatalf("unexpected first node: %+v", plan[0])
	}
	if plan[1].Connector != "&&" {
		t.Fatalf("second connector=%q want &&", plan[1].Connector)
	}
	if plan[1].Source != "pnpm --filter @rodsandbox/runtime-agent deploy --prod /bundle" {
		t.Fatalf("flags escaped their owning command: %+v", plan[1])
	}
}

func TestDockerNestedLifecycleCommandUsesASTSyntaxHighlighting(t *testing.T) {
	input := strings.Join([]string{
		"#17 [build 1/1] RUN pnpm build",
		"#17 0.1 > tsc -p tsconfig.json",
		"#17 DONE 0.2s",
	}, "\n") + "\n"

	opts := Options{
		Mode:  Transform,
		Tool:  Auto,
		Color: true,
		SemanticColors: SemanticColors{
			Info: "38;2;10;20;30",
			Code: "38;2;70;80;90",
		},
	}
	var out bytes.Buffer
	if err := New(opts).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	if !strings.Contains(raw, "\x1b[1;38;2;10;20;30mtsc\x1b[0m") ||
		!strings.Contains(raw, "\x1b[38;2;70;80;90m-p\x1b[0m") {
		t.Fatalf("nested command did not use AST shell highlighting:\n%q", raw)
	}
}

func TestDockerChildStepBadgeInheritsParentAccentAsBackground(t *testing.T) {
	opts := Options{
		Color: true,
		SemanticColors: SemanticColors{
			Code: "38;2;187;154;247",
			Info: "38;2;122;162;247",
		},
	}
	rendered := renderDockerNestedStep(
		2, 1, "0.503", TypeScript, PNPM,
		"> tsc -p tsconfig.json",
		opts,
	)
	if !strings.Contains(rendered, "\x1b[1;30;48;2;187;154;247m 2.1 \x1b[0m") {
		t.Fatalf("child step does not inherit parent accent background:\n%q", rendered)
	}

	headerSteps := newDockerBuildSteps()
	headerSteps.opts = opts
	header, ok := headerSteps.format("#17 [build 2/9] RUN pnpm build\n")
	if !ok {
		t.Fatal("parent header not recognized")
	}
	if !strings.Contains(header, "\x1b[1;38;2;187;154;247mSTEP 1\x1b[0m") {
		t.Fatalf("parent step accent does not match child badge source:\n%q", header)
	}
}

func TestDockerNestedDiagnosticChildBadgeInheritsParentAccent(t *testing.T) {
	d := &Diagnostic{Tool: TypeScript, Level: Error, Code: "TS2322", Message: "broken"}
	opts := Options{
		Mode:           Transform,
		Color:          true,
		SemanticColors: SemanticColors{Code: "38;2;187;154;247"},
	}
	got := renderDockerNestedDiagnostic(3, 2, "0.8", TypeScript, PNPM, d, opts)
	if !strings.Contains(got, "\x1b[1;30;48;2;187;154;247m 3.2 \x1b[0m") {
		t.Fatalf("diagnostic child badge lost parent accent inheritance:\n%q", got)
	}
}
