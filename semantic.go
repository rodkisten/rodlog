package rodlog

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"strings"

)

type DiagnosticTextChange struct {
	File        string `json:"file"`
	DisplayFile string `json:"display_file,omitempty"`
	Line        int    `json:"line,omitempty"`
	Column      int    `json:"column,omitempty"`
	EndLine     int    `json:"end_line,omitempty"`
	EndColumn   int    `json:"end_column,omitempty"`
	OldText     string `json:"old_text,omitempty"`
	NewText     string `json:"new_text,omitempty"`
}

type DiagnosticFix struct {
	Description       string                 `json:"description"`
	FixName           string                 `json:"fix_name,omitempty"`
	FixID             string                 `json:"fix_id,omitempty"`
	FixAllDescription string                 `json:"fix_all_description,omitempty"`
	Changes           []DiagnosticTextChange `json:"changes,omitempty"`
}

type Diagnostic struct {
	Tool                Tool             `json:"tool"`
	Level               Level            `json:"level"`
	Code                string           `json:"code,omitempty"`
	File                string           `json:"file,omitempty"`
	DisplayFile         string           `json:"display_file,omitempty"`
	Line                int              `json:"line,omitempty"`
	Column              int              `json:"column,omitempty"`
	Message             string           `json:"message"`
	SourceLines         []string         `json:"source_lines,omitempty"`
	ContextBefore       *int             `json:"context_before,omitempty"`
	ContextAfter        *int             `json:"context_after,omitempty"`
	Spans               []DiagnosticSpan `json:"spans,omitempty"`
	Notes               []string         `json:"notes,omitempty"`
	Help                []string         `json:"help,omitempty"`
	Related             []*Diagnostic    `json:"related,omitempty"`
	Signature           string           `json:"signature,omitempty"`
	SignatureFocus      string           `json:"signature_focus,omitempty"`
	SignatureFocusStart int              `json:"signature_focus_start,omitempty"`
	SignatureFocusEnd   int              `json:"signature_focus_end,omitempty"`
	SignatureFocusLabel string           `json:"signature_focus_label,omitempty"`
	Documentation       string           `json:"documentation,omitempty"`
	Fixes               []DiagnosticFix  `json:"fixes,omitempty"`
}

var (
	tsLocation      = regexp.MustCompile(`^(.+?)\((\d+),(\d+)\):\s*(error|warning)\s+(TS\d+):\s*(.+)$`)
	tsColon         = regexp.MustCompile(`^(.+?):(\d+):(\d+)\s*[-:]\s*(error|warning)\s+(TS\d+):\s*(.+)$`)
	tsPlain         = regexp.MustCompile(`^(error|warning)\s+(TS\d+):\s*(.+)$`)
	npmPrefix       = regexp.MustCompile(`(?i)^npm\s+(ERR!|error|WARN|warn|notice)\s*(.*)$`)
	gcloudPrefix    = regexp.MustCompile(`^(ERROR|WARNING):\s*(?:\(gcloud(?:\.[^)]+)?\)\s*)?(.+)$`)
	dockerPrefix    = regexp.MustCompile(`(?i)^(?:ERROR:\s*)?(?:failed to solve|failed to compute cache key|dockerfile parse error):\s*(.+)$`)
	dockerLocation  = regexp.MustCompile(`(?i)^Dockerfile:(\d+)(?::(\d+))?\b`)
	wranglerPrefix  = regexp.MustCompile(`^(?:✘\s*)?\[(ERROR|WARNING)\]\s*(.+)$`)
	wranglerError   = regexp.MustCompile(`(?i)^(?:✘\s*)?(error|warning):\s*(.+)$`)
	runnerAssertion = regexp.MustCompile(`(?i)^(?:AssertionError:\s*)?expected\s+(.+?)\s+to\s+(?:deeply\s+)?(?:equal|be)\s+(.+?)\.?$`)
	vitestFailure   = regexp.MustCompile(`^\s*(?:❯|✖|×)\s+(.+)$`)
	nodeTestFailure = regexp.MustCompile(`^\s*(?:✖\s+|not ok\s+\d+\s*-\s*)(.+)$`)
)

func ParseDiagnostic(tool Tool, input string) *Diagnostic {
	if diagnostic := parseRolldownDiagnostic(input); diagnostic != nil { return diagnostic }
	line := stripANSITrimmed(input)
	if line == "" {
		return nil
	}

	if tool == Auto || tool == Generic {
		tool = Detect(line)
	}

	if tool == Rust {
		d := parseRustDiagnostic(line)
		if d != nil {
			applyContextEnv(d)
		}
		return d
	}

	d := &Diagnostic{
		Tool:  tool,
		Level: Error,
	}
	applyContextEnv(d)

	switch tool {
	case PNPM:
		return parsePNPMDiagnostic(d, line)
	case GoCompiler:
		return parseGoDiagnostic(d, line)
	case TypeScript:
		return parseTypeScriptDiagnostic(d, line)
	case NPM:
		return parseNPMDiagnostic(d, line)
	case GCloud:
		return parseGCloudDiagnostic(d, line)
	case Docker:
		return parseDockerDiagnostic(d, line)
	case Vitest, NodeTest:
		return parseTestRunnerDiagnostic(d, tool, line)
	case Wrangler:
		return parseWranglerDiagnostic(d, line)
	default:
		return nil
	}
}

func applyContextEnv(d *Diagnostic) {
	if raw := os.Getenv("RODLOG_CONTEXT_BEFORE"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			d.ContextBefore = &n
		}
	}
	if raw := os.Getenv("RODLOG_CONTEXT_AFTER"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			d.ContextAfter = &n
		}
	}
}

func primarySpan(file string, line, column int) []DiagnosticSpan {
	return []DiagnosticSpan{{
		File:    file,
		Line:    line,
		Column:  column,
		Primary: true,
	}}
}

func parsePNPMDiagnostic(d *Diagnostic, line string) *Diagnostic {
	m := pnpmDiagnostic.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	d.Code, d.Message = m[1], m[2]
	if strings.HasPrefix(m[1], "WARN") {
		d.Level = Warning
	}
	return d
}

func parseGoDiagnostic(d *Diagnostic, line string) *Diagnostic {
	m := goDiagnostic.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	d.File, d.Message = m[1], m[4]
	d.Line, _ = strconv.Atoi(m[2])
	d.Column, _ = strconv.Atoi(m[3])
	d.Spans = primarySpan(d.File, d.Line, d.Column)
	return d
}

func parseTypeScriptDiagnostic(d *Diagnostic, line string) *Diagnostic {
	if strings.HasPrefix(line, "{") {
		var structured Diagnostic
		if json.Unmarshal([]byte(line), &structured) == nil &&
			structured.Tool == TypeScript &&
			structured.Code != "" &&
			structured.Message != "" {
			if d.ContextBefore != nil {
				structured.ContextBefore = d.ContextBefore
			}
			if d.ContextAfter != nil {
				structured.ContextAfter = d.ContextAfter
			}
			return &structured
		}
	}

	for _, re := range []*regexp.Regexp{tsLocation, tsColon} {
		if m := re.FindStringSubmatch(line); m != nil {
			d.File = m[1]
			d.Line, _ = strconv.Atoi(m[2])
			d.Column, _ = strconv.Atoi(m[3])
			if m[4] == "warning" {
				d.Level = Warning
			}
			d.Code, d.Message = m[5], m[6]
			d.Spans = primarySpan(d.File, d.Line, d.Column)
			return d
		}
	}

	if m := tsPlain.FindStringSubmatch(line); m != nil {
		if m[1] == "warning" {
			d.Level = Warning
		}
		d.Code, d.Message = m[2], m[3]
		return d
	}

	return nil
}

func parseNPMDiagnostic(d *Diagnostic, line string) *Diagnostic {
	m := npmPrefix.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	d.Message = strings.TrimSpace(m[2])
	if d.Message == "" {
		return nil
	}
	switch strings.ToLower(m[1]) {
	case "warn":
		d.Level = Warning
	case "notice":
		d.Level = Info
	}
	return d
}

func parseGCloudDiagnostic(d *Diagnostic, line string) *Diagnostic {
	m := gcloudPrefix.FindStringSubmatch(line)
	if m == nil {
		return nil
	}
	if m[1] == "WARNING" {
		d.Level = Warning
	}
	d.Message = m[2]
	return d
}

func parseDockerDiagnostic(d *Diagnostic, line string) *Diagnostic {
	if m := dockerPrefix.FindStringSubmatch(line); m != nil {
		d.Message = m[1]
		return d
	}
	if m := dockerLocation.FindStringSubmatch(line); m != nil {
		d.File = "Dockerfile"
		d.Line, _ = strconv.Atoi(m[1])
		if m[2] != "" {
			d.Column, _ = strconv.Atoi(m[2])
		}
		d.Message = line
		return d
	}
	return nil
}

func parseTestRunnerDiagnostic(d *Diagnostic, tool Tool, line string) *Diagnostic {
	if runnerAssertion.MatchString(line) {
		d.Message = line
		return d
	}
	if tool == Vitest {
		if m := vitestFailure.FindStringSubmatch(line); m != nil {
			d.Message = m[1]
			return d
		}
		return nil
	}
	if m := nodeTestFailure.FindStringSubmatch(line); m != nil {
		d.Message = m[1]
		return d
	}
	return nil
}

func parseWranglerDiagnostic(d *Diagnostic, line string) *Diagnostic {
	if m := wranglerPrefix.FindStringSubmatch(line); m != nil {
		if m[1] == "WARNING" {
			d.Level = Warning
		}
		d.Message = m[2]
		return d
	}
	if m := wranglerError.FindStringSubmatch(line); m != nil {
		if strings.EqualFold(m[1], "warning") {
			d.Level = Warning
		}
		d.Message = m[2]
		return d
	}
	return nil
}
