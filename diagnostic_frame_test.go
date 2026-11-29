package rodlog

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiagnosticFrameAndSummary(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	if err := os.MkdirAll("src", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("src", "a.ts"), []byte("const a = 1;\nconst b = 2;\nconst c = 3;\n"), 0600); err != nil {
		t.Fatal(err)
	}
	input := "src/a.ts(2,7): error TS2322: invalid type\nsrc/a.ts(2,7): error TS2322: invalid type\nsrc/a.ts(3,3): warning TS6133: unused\n"
	var out bytes.Buffer
	if err := New(Options{Tool: TypeScript, Mode: Transform, Color: true}).Process(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	plain := ansiPattern.ReplaceAllString(out.String(), "")
	if !strings.Contains(out.String(), "\x1b[38;") {
		t.Fatal("expected source syntax highlighting")
	}
	for _, want := range []string{"const b = 2", "^", "1 error", "1 warning"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in %q", want, out.String())
		}
	}
	if strings.Count(out.String(), "invalid type") != 1 {
		t.Fatalf("duplicate diagnostic not removed: %q", out.String())
	}
}

func TestDiagnosticFrameRejectsTraversal(t *testing.T) {
	if got := diagnosticFrame(&Diagnostic{File: "../secret", Line: 1}); got != "" {
		t.Fatalf("unsafe file path: %q", got)
	}
}

func TestDiagnosticFrameContextPreservesSyntaxHighlightingAndDimsOnlyContext(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)

	if err := os.MkdirAll("src", 0755); err != nil {
		t.Fatal(err)
	}
	source := strings.Join([]string{
		"const before: string = \"before\";",
		"const target: number = \"wrong\";",
		"const after: boolean = true;",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join("src", "context.ts"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}

	d := &Diagnostic{
		Tool:   TypeScript,
		File:   "src/context.ts",
		Line:   2,
		Column: 24,
		Spans:  []DiagnosticSpan{{File: "src/context.ts", Line: 2, Column: 24, EndColumn: 31, Primary: true}},
	}
	got := diagnosticFrame(d, SyntaxTheme{Style: "monokai", Profile: "truecolor"})
	plain := ansiPattern.ReplaceAllString(got, "")

	for _, want := range []string{"const before", "const target", "const after", "^^^^^^^"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q from frame:\n%s", want, plain)
		}
	}
	if strings.Count(got, "\x1b[2m") < 2 {
		t.Fatalf("context lines are not faint while preserving ANSI: %q", got)
	}

	targetLine := ""
	for _, line := range strings.Split(got, "\n") {
		if strings.Contains(ansiPattern.ReplaceAllString(line, ""), "const target") {
			targetLine = line
			break
		}
	}
	if targetLine == "" {
		t.Fatalf("target line missing: %q", got)
	}
	if strings.Contains(targetLine, "\x1b[2m") {
		t.Fatalf("target line must remain primary, not faint: %q", targetLine)
	}
	if !strings.Contains(targetLine, "\x1b[1m") {
		t.Fatalf("target line must be emphasized while preserving syntax: %q", targetLine)
	}
	if !strings.Contains(got, "\x1b[38;2;") {
		t.Fatalf("syntax colors disappeared from context frame: %q", got)
	}
}

func TestDiagnosticFrameUsesStructuredSourceLines(t *testing.T) {
	before, after := 1, 1
	d := &Diagnostic{
		Tool:          TypeScript,
		File:          "src/virtual.ts",
		Line:          42,
		Column:        7,
		ContextBefore: &before,
		ContextAfter:  &after,
		SourceLines: []string{
			"const before = 1;",
			"const target = nope;",
			"const after = 3;",
		},
		Spans: []DiagnosticSpan{{File: "src/virtual.ts", Line: 42, Column: 7, EndColumn: 13, Primary: true}},
	}
	got := diagnosticFrame(d, SyntaxTheme{Style: "monokai", Profile: "truecolor"})
	plain := ansiPattern.ReplaceAllString(got, "")
	for _, want := range []string{"41 |", "42 |", "43 |", "const target"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("structured source frame missing %q:\n%s", want, plain)
		}
	}
	if strings.Count(got, "\x1b[2m") < 2 {
		t.Fatalf("structured context should be faint: %q", got)
	}
}

func TestStructuredSourceWindowUsesOriginalSpanCoordinates(t *testing.T) {
	before, after := 1, 1
	d := &Diagnostic{
		Tool:          TypeScript,
		File:          "src/window.ts",
		Line:          42,
		Column:        7,
		ContextBefore: &before,
		ContextAfter:  &after,
		SourceLines: []string{
			"const before = 1;",
			"const target = nope;",
			"const after = 3;",
		},
		Spans: []DiagnosticSpan{{
			File: "src/window.ts", Line: 42, Column: 7, EndColumn: 13, Primary: true,
		}},
	}
	got := diagnosticFrame(d, SyntaxTheme{Style: "monokai", Profile: "truecolor"})
	plain := ansiPattern.ReplaceAllString(got, "")
	if !strings.Contains(plain, "42 | const target = nope;") {
		t.Fatalf("target line lost original file coordinates:\n%s", plain)
	}
	if !strings.Contains(plain, "^^^^^^") {
		t.Fatalf("span caret did not use original diagnostic coordinates:\n%s", plain)
	}
}

func TestDiagnosticFrameContextIsDimmedWithoutLosingTokenColors(t *testing.T) {
	before, after := 1, 1
	d := &Diagnostic{
		Tool: TypeScript, File: "src/virtual.ts", Line: 42, Column: 7,
		ContextBefore: &before, ContextAfter: &after,
		SourceLines: []string{
			"const before: string = \"hello\";",
			"const target: number = \"wrong\";",
			"const after: boolean = true;",
		},
	}
	got := diagnosticFrame(d, SyntaxTheme{Style: "monokai", Profile: "truecolor"})
	var contextLines []string
	for _, line := range strings.Split(got, "\n") {
		plain := ansiPattern.ReplaceAllString(line, "")
		if strings.Contains(plain, "const before") || strings.Contains(plain, "const after") {
			contextLines = append(contextLines, line)
		}
	}
	if len(contextLines) != 2 {
		t.Fatalf("expected two context lines: %q", got)
	}
	for _, line := range contextLines {
		if !strings.Contains(line, "\x1b[2m") {
			t.Fatalf("context line is not dim: %q", line)
		}
		if !strings.Contains(line, "\x1b[38;2;") {
			t.Fatalf("context line lost syntax token colors: %q", line)
		}
	}
}
