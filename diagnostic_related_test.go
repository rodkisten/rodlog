package rodlog

import (
	"strings"
	"testing"
)

func TestTypeScriptRelatedSectionsUseSemanticSymbols(t *testing.T) {
	d := &Diagnostic{
		Tool:        TypeScript,
		Level:       Error,
		Code:        "TS2769",
		File:        "testdata/src/call.ts",
		DisplayFile: "src/call.ts",
		Line:        10,
		Column:      3,
		Message:     "No overload matches this call.",
		Related: []*Diagnostic{
			{File: "testdata/src/service.ts", DisplayFile: "src/service.ts", Line: 1, Column: 1, Message: "Symbol declared here", Signature: "format(value: string): string", Documentation: "Formats a value."},
			{File: "testdata/src/service.ts", DisplayFile: "src/service.ts", Line: 2, Column: 1, Message: "Symbol declared here", Signature: "format(value: number, precision: number): string"},
			{File: "testdata/src/service.ts", DisplayFile: "src/service.ts", Line: 3, Column: 1, Message: "Symbol declared here", Signature: "format(value: Date, locale?: string): string"},
		},
	}
	plain := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal)), "")
	for _, want := range []string{"◇ 3 candidate signatures", "ƒ format(value: string): string", "⌖ src/service.ts:1:1", "ⓘ Formats a value."} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in %q", want, plain)
		}
	}
}

func TestRelatedDetailModes(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322", File: "src/a.ts", Line: 1, Column: 1,
		Message: "Type 'string' is not assignable to type 'UserId'.",
		Related: []*Diagnostic{
			{File: "src/types.ts", Line: 3, Column: 1, Message: "Expected type declared here", Signature: "type UserId = Brand<string, \"UserId\">", Documentation: "Primary identifier."},
			{File: "src/a.ts", Line: 1, Column: 7, Message: "Symbol declared here", Signature: "id: string"},
			{File: "src/types.ts", Line: 1, Column: 1, Message: "Compiler related information"},
		},
	}
	icons := resolveDiagnosticIcons(DiagnosticIcons{}, true)

	compact := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(d, SemanticColors{}, icons, SyntaxTheme{}, DetailCompact)), "")
	if !strings.Contains(compact, "Expected type") || strings.Contains(compact, "Primary identifier.") || !strings.Contains(compact, "--detail=verbose") {
		t.Fatalf("unexpected compact output: %q", compact)
	}

	normal := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(d, SemanticColors{}, icons, SyntaxTheme{}, DetailNormal)), "")
	if !strings.Contains(normal, "Primary identifier.") || !strings.Contains(normal, "Compiler related information") {
		t.Fatalf("unexpected normal output: %q", normal)
	}

	verbose := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(d, SemanticColors{}, icons, SyntaxTheme{}, DetailVerbose)), "")
	if strings.Contains(verbose, "--detail=verbose") || !strings.Contains(verbose, "id: string") {
		t.Fatalf("unexpected verbose output: %q", verbose)
	}
}

func TestSignatureFocusHighlightsExpectedParameter(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2345", File: "src/call.ts", Line: 4, Column: 9,
		Message: "Argument of type 'number' is not assignable to parameter of type 'UserId'.",
		Related: []*Diagnostic{{
			File: "src/service.ts", Line: 10, Column: 1, Message: "Defined here (resolved or recovery signature)",
			Signature:           "(repository: UserRepository, id: UserId): Promise<User>",
			SignatureFocus:      "id: UserId",
			SignatureFocusLabel: "argument 2 expects this parameter",
		}},
	}
	plain := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	for _, want := range []string{"id: UserId", "↳ argument 2 expects this parameter"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q in %q", want, plain)
		}
	}
}

func TestSignatureFocusUsesExactOffsets(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322", Message: "bad return",
		Related: []*Diagnostic{{
			File: "src/service.ts", Line: 1, Column: 1, Message: "Return type declared here",
			Signature:      "(value: string): string",
			SignatureFocus: "string", SignatureFocusStart: 17, SignatureFocusEnd: 23,
			SignatureFocusLabel: "function returns this type",
		}},
	}
	plain := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	if !strings.Contains(plain, "◆ Return type") || !strings.Contains(plain, "↳ function returns this type") {
		t.Fatalf("unexpected focused return output: %q", plain)
	}
}

func TestExpectedPropertyFocusLabel(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322", Message: "bad property",
		Related: []*Diagnostic{{
			File: "src/types.ts", Line: 5, Column: 3, Message: "Expected property declared here",
			Signature: "id: UserId", SignatureFocus: "id: UserId",
			SignatureFocusLabel: "property 'id' expects this type",
		}},
	}
	plain := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	if !strings.Contains(plain, "◆ Expected property") || !strings.Contains(plain, "property 'id' expects this type") {
		t.Fatalf("unexpected property focus output: %q", plain)
	}
}

func TestQuickFixPreviewRendering(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2551", File: "src/fix.ts", Line: 3, Column: 15,
		Message: "Property 'toUppercase' does not exist on type 'string'. Did you mean 'toUpperCase'?",
		Fixes: []DiagnosticFix{{
			Description: "Change spelling to 'toUpperCase'",
			FixName:     "spelling",
			Changes: []DiagnosticTextChange{{
				File: "src/fix.ts", Line: 3, Column: 15,
				OldText: "toUppercase", NewText: "toUpperCase",
			}},
		}},
	}
	plain := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	for _, want := range []string{
		"✦ Quick fix: Change spelling to 'toUpperCase'",
		"⌖ src/fix.ts:3:15",
		"- toUppercase",
		"+ toUpperCase",
	} {
		if !strings.Contains(plain, want) {
			t.Fatalf("missing quick-fix preview %q in %q", want, plain)
		}
	}
}

func TestDiagnosticCountPluralizesQuickFix(t *testing.T) {
	if got := diagnosticCount(1, "quick fix"); got != "1 quick fix" {
		t.Fatalf("singular quick fix count = %q", got)
	}
	if got := diagnosticCount(2, "quick fix"); got != "2 quick fixes" {
		t.Fatalf("plural quick fix count = %q", got)
	}
}

func TestLowConfidenceQuickFixesAreHiddenUnlessVerbose(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2339", Message: "missing property",
		Fixes: []DiagnosticFix{
			{Description: "Declare property 'user'", Changes: []DiagnosticTextChange{{File: "src/types.ts", NewText: "user: any;"}}},
			{Description: "Add index signature for property 'user'", Changes: []DiagnosticTextChange{{File: "src/types.ts", NewText: "[x: string]: any;"}}},
		},
	}
	normal := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	if strings.Contains(normal, "user: any") {
		t.Fatalf("unsafe quick fix leaked into normal detail: %q", normal)
	}
	if !strings.Contains(normal, diagnosticCount(2, "low-confidence quick fix")+" hidden") {
		t.Fatalf("hidden quick-fix summary missing from normal detail: %q", normal)
	}
	verbose := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailVerbose,
	)), "")
	if !strings.Contains(verbose, "Low-confidence fix") || !strings.Contains(verbose, "user: any") {
		t.Fatalf("verbose detail should expose low-confidence fix previews: %q", verbose)
	}
}

func TestTypeScriptLongCompilerMessageIsCollapsedOutsideVerbose(t *testing.T) {
	message := strings.Join([]string{
		"No overload matches this call.",
		"Overload 1 gave the following error with an intentionally very long signature that should not dominate a narrow terminal.",
		"detail 1",
		"detail 2",
		"detail 3",
		"detail 4",
		"detail 5",
		"detail 6",
		"detail 7",
		"detail 8",
		"detail 9",
	}, "\n")
	d := &Diagnostic{Tool: TypeScript, Level: Error, Code: "TS2769", Message: message}
	normal := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	if !strings.Contains(normal, "6 more compiler lines · --detail=verbose") || strings.Contains(normal, "detail 9") {
		t.Fatalf("normal detail did not collapse long compiler message: %q", normal)
	}
	if !strings.Contains(normal, "dominate a narrow terminal") {
		t.Fatalf("normal overload line lost its original content: %q", normal)
	}
	verbose := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailVerbose,
	)), "")
	if !strings.Contains(verbose, "detail 9") || strings.Contains(verbose, "more compiler lines") {
		t.Fatalf("verbose detail should retain full compiler message: %q", verbose)
	}
}

func TestExpectedReceivedDoesNotRepeatCompareSuggestion(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322",
		Message: "Type 'number' is not assignable to type 'string'.",
	}
	plain := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	if !strings.Contains(plain, "Expected: string") || !strings.Contains(plain, "Received: number") {
		t.Fatalf("expected/received missing: %q", plain)
	}
	if strings.Contains(plain, "Compare the expected and actual types") {
		t.Fatalf("redundant suggestion still rendered: %q", plain)
	}
}

func TestMultilineRelatedSignatureIsPreviewedOutsideVerbose(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322", Message: "bad serializable",
		Related: []*Diagnostic{{
			File: "src/types.ts", Line: 87, Column: 1, Message: "Type declared here",
			Signature: "type Serializable = | string\n| number\n| boolean\n| null\n| Serializable[]\n| { [key: string]: Serializable }",
		}},
	}
	normal := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailNormal,
	)), "")
	if !strings.Contains(normal, "type Serializable") || !strings.Contains(normal, "…") || strings.Contains(normal, "{ [key: string]: Serializable }") {
		t.Fatalf("normal signature preview is too verbose: %q", normal)
	}
	verbose := ansiPattern.ReplaceAllString(string(renderDiagnosticWithDetail(
		d, SemanticColors{}, resolveDiagnosticIcons(DiagnosticIcons{}, true), SyntaxTheme{}, DetailVerbose,
	)), "")
	if !strings.Contains(verbose, "{ [key: string]: Serializable }") {
		t.Fatalf("verbose signature lost full declaration: %q", verbose)
	}
}

func TestLinkedDiagnosticUsesVitestStyleErrorBlock(t *testing.T) {
	d := &Diagnostic{
		Tool: TypeScript, Level: Error, Code: "TS2322",
		File: "src/a.ts", Line: 3, Column: 7,
		Message: "Type 'number' is not assignable to type 'string'.",
	}
	raw := string(renderLinkedDiagnostic(d, Options{
		Color:          true,
		SemanticColors: SemanticColors{Error: "38;2;247;118;142"},
	}))
	plain := ansiPattern.ReplaceAllString(raw, "")
	if !strings.HasPrefix(plain, strings.Repeat("┄", responsiveDividerWidth(Options{}))+"\n") {
		t.Fatalf("diagnostic block separator missing: %q", plain)
	}
	if !strings.Contains(raw, "\x1b[1;7;38;2;247;118;142m") {
		t.Fatalf("ERROR severity badge is not highlighted: %q", raw)
	}
}

func TestLinkedDiagnosticASCIISeparator(t *testing.T) {
	d := &Diagnostic{Tool: TypeScript, Level: Error, Code: "TS2322", Message: "bad"}
	plain := ansiPattern.ReplaceAllString(string(renderLinkedDiagnostic(d, Options{
		Color: true, ASCIISymbols: true,
	})), "")
	if !strings.HasPrefix(plain, strings.Repeat(".", responsiveDividerWidth(Options{}))+"\n") {
		t.Fatalf("ASCII diagnostic separator missing: %q", plain)
	}
}
