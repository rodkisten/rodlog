package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	pnpmProgress = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm)?$`)
	pnpmScope = regexp.MustCompile(`^Scope:\s+(.+)package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	pnpmProgress = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm)?$`)
)
	pnpmDeprecated = regexp.MustCompile(`^(?:WARN\s+)?(\d+)\s+deprecated subdependencies foundpackage rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	pnpmProgress = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm)?$`)
)
	pnpmCorepackDownload = regexp.MustCompile(`^!\s+Corepack is about to download\s+(.*/pnpm-([^/]+)\.tgz)package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	pnpmProgress = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm)?$`)
)
	pnpmLifecycle = regexp.MustCompile(`^>\s+(@[^@\s]+/[^@\s]+|[^@\s]+)@([^\s]+)\s+([^\s]+)\s+(.+)package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	pnpmProgress = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm)?$`)
)
	pnpmNodeDeprecation = regexp.MustCompile(`^\(node:\d+\)\s+\[(DEP\d+)\]\s+DeprecationWarning:\s*(.+)package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	pnpmProgress = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm)?$`)
)
)

func isPNPMOutput(input string) bool {
	line := strings.TrimSpace(ansiPattern.ReplaceAllString(input, ""))
	if line == "" {
		return false
	}
	if pnpmDiagnostic.MatchString(line) || pnpmProgress.MatchString(line) || pnpmPackages.MatchString(line) || pnpmDone.MatchString(line) || pnpmScope.MatchString(line) {
		return true
	}
	for _, prefix := range []string{
		"Lockfile is up to date",
		"Packages are copied from the content-addressable store",
		"Content-addressable store is at:",
		"Virtual store is at:",
		"Issues with peer dependencies found",
		"Skipped build scripts:",
	} {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

func highlightPNPM(input string, opts Options) (string, bool) {
	return highlightPNPMMode(input, opts, true)
}

func highlightPNPMMode(input string, opts Options, includeTool bool) (string, bool) {
	colors := opts.SemanticColors
	icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
	trimmedRight := strings.TrimRight(input, "\r\n")
	ending := input[len(trimmedRight):]
	line := strings.TrimSpace(ansiPattern.ReplaceAllString(trimmedRight, ""))
	if !isPNPMOutput(line) {
		return "", false
	}

	info := semanticColor(colors.Info, "36")
	success := semanticColor(colors.Success, "32")
	warning := semanticColor(colors.Warning, "33")
	muted := semanticColor(colors.Muted, "2")

	if m := pnpmProgress.FindStringSubmatch(line); m != nil {
		parts := []string{
			wrapANSI(muted, "resolved")+" "+wrapANSI(info, m[1]),
			wrapANSI(muted, "· reused")+" "+wrapANSI(success, m[2]),
			wrapANSI(muted, "· downloaded")+" "+wrapANSI(info, m[3]),
			wrapANSI(muted, "· added")+" "+wrapANSI(success, m[4]),
		}
		return pnpmPrefix(info, opts, includeTool) + strings.Join(parts, " ") + ending, true
	}
	if m := pnpmPackages.FindStringSubmatch(line); m != nil {
		return pnpmPrefix(info, opts, includeTool) + wrapANSI(success, "packages "+m[1]) + ending, true
	}
	if m := pnpmDone.FindStringSubmatch(line); m != nil {
		prefix := ""
		if includeTool { prefix = wrapANSI(success, icons.Success+" pnpm") + "  " }
		return prefix + wrapANSI(success, icons.Success+" done") + " " + dimDockerDuration(m[1]) + ending, true
	}
	if m := pnpmScope.FindStringSubmatch(line); m != nil {
		return pnpmPrefix(info, opts, includeTool) + wrapANSI(muted, "scope") + " " + m[1] + ending, true
	}
	if strings.HasPrefix(line, "Lockfile is up to date") {
		prefix := ""
		if includeTool { prefix = wrapANSI(success, icons.Success+" pnpm") + "  " }
		return prefix + wrapANSI(success, icons.Success+" "+line) + ending, true
	}
	if strings.Contains(line, "peer dependencies") {
		prefix := ""
		if includeTool { prefix = wrapANSI(warning, icons.Warning+" pnpm") + "  " }
		return prefix + wrapANSI(warning, icons.Warning+" "+line) + ending, true
	}
	if m := pnpmDiagnostic.FindStringSubmatch(line); m != nil {
		level := warning
		symbol := icons.Warning
		if strings.HasPrefix(m[1], "ERR_") {
			level = semanticColor(colors.Error, "31")
			symbol = icons.Error
		}
		prefix := ""
		if includeTool { prefix = wrapANSI(level, symbol+" pnpm") + "  " }
		return prefix + wrapANSI(level, symbol+" "+m[1]) + "  " + m[2] + ending, true
	}
	// Store and deployment chatter is useful context but should stay quiet.
	return pnpmPrefix(info, opts, includeTool) + wrapANSI(muted, line) + ending, true
}

func pnpmPrefix(color string, opts Options, includeTool bool) string {
	if !includeTool {
		return ""
	}
	return wrapANSI(color, toolLabel(PNPM, opts)) + "  "
}

func pnpmProgressCount(input string) int {
	m := pnpmProgress.FindStringSubmatch(strings.TrimSpace(input))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

func toolLabel(tool Tool, opts Options) string {
	icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
	name := string(tool)
	switch tool {
	case TypeScript:
		name = "tsc"
	case GoCompiler:
		name = "go"
	}
	return fmt.Sprintf("%s %s", icons.Definition, name)
}


type pnpmProgressSnapshot struct {
	Resolved   int
	Reused     int
	Downloaded int
	Added      int
}

type pnpmSession struct {
	Scope           string
	Action          string
	Qualifiers      []string
	PackagePath     string
	CorepackVersion string
	LockfileCurrent bool
	Deprecated      int
	NodeWarnings    []string
	FirstProgress   *pnpmProgressSnapshot
	LastProgress    *pnpmProgressSnapshot
	Duration        string
	IntroEmitted    bool
	SummaryEmitted  bool
}

func newPNPMSession(command string) *pnpmSession {
	s := &pnpmSession{}
	source := strings.TrimSpace(command)
	if strings.HasPrefix(strings.ToUpper(source), "RUN ") {
		source = strings.TrimSpace(source[4:])
	}

	if analysis, err := AnalyzeShell(source, "sh"); err == nil {
		for _, command := range analysis.Commands {
			if command.Tool != PNPM {
				continue
			}
			s.absorbCommand(command.Args)
			break
		}
	}

	if s.Action == "" {
		for _, action := range []string{"install", "add", "update", "build", "deploy", "test", "run", "exec"} {
			if regexp.MustCompile(`(?:^|\s)` + regexp.QuoteMeta(action) + `(?:\s|$)`).MatchString(source) {
				s.Action = action
				break
			}
		}
	}
	if s.Action == "" {
		s.Action = "command"
	}
	return s
}

func (s *pnpmSession) absorbCommand(args []string) {
	if s == nil {
		return
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--filter" && i+1 < len(args):
			i++
			s.Scope = normalizePNPMScope(args[i])
		case strings.HasPrefix(arg, "--filter="):
			s.Scope = normalizePNPMScope(strings.TrimPrefix(arg, "--filter="))
		case arg == "--frozen-lockfile":
			s.addQualifier("frozen-lockfile")
		case arg == "--ignore-scripts":
			s.addQualifier("ignore-scripts")
		case arg == "--offline":
			s.addQualifier("offline")
		case arg == "--prefer-offline":
			s.addQualifier("prefer-offline")
		case isPNPMAction(arg) && s.Action == "":
			s.Action = arg
		}
	}
}

func normalizePNPMScope(scope string) string {
	scope = strings.TrimSpace(scope)
	scope = strings.TrimSuffix(scope, "...")
	return scope
}

func isPNPMAction(value string) bool {
	switch value {
	case "install", "add", "update", "build", "deploy", "test", "run", "exec":
		return true
	default:
		return false
	}
}

func (s *pnpmSession) addQualifier(value string) {
	for _, existing := range s.Qualifiers {
		if existing == value {
			return
		}
	}
	s.Qualifiers = append(s.Qualifiers, value)
}

func (s *pnpmSession) consume(body string, opts Options) (string, bool) {
	if s == nil {
		return "", false
	}
	line := strings.TrimSpace(ansiPattern.ReplaceAllString(body, ""))
	if line == "" {
		return "", false
	}

	if match := pnpmLifecycle.FindStringSubmatch(line); match != nil {
		s.Scope = normalizePNPMScope(match[1])
		s.Action = match[3]
		s.PackagePath = match[4]
		return s.renderIntro(opts), true
	}
	if match := pnpmCorepackDownload.FindStringSubmatch(line); match != nil {
		s.CorepackVersion = match[2]
		return s.renderIntro(opts), true
	}
	if match := pnpmNodeDeprecation.FindStringSubmatch(line); match != nil {
		s.NodeWarnings = appendUniqueString(s.NodeWarnings, match[1]+" · "+match[2])
		return s.renderIntro(opts), true
	}
	if strings.HasPrefix(line, "Lockfile is up to date") {
		s.LockfileCurrent = true
		return s.renderIntro(opts), true
	}
	if match := pnpmProgress.FindStringSubmatch(line); match != nil {
		snapshot := pnpmProgressSnapshot{
			Resolved: atoiPNPM(match[1]),
			Reused: atoiPNPM(match[2]),
			Downloaded: atoiPNPM(match[3]),
			Added: atoiPNPM(match[4]),
		}
		if s.FirstProgress == nil {
			copy := snapshot
			s.FirstProgress = &copy
		}
		copy := snapshot
		s.LastProgress = &copy
		return s.renderIntro(opts), true
	}
	if match := pnpmDeprecated.FindStringSubmatch(line); match != nil {
		s.Deprecated = atoiPNPM(match[1])
		return s.renderIntro(opts), true
	}
	if match := pnpmDone.FindStringSubmatch(line); match != nil {
		s.Duration = match[1]
		return s.renderSummary(opts), true
	}

	return "", false
}

func atoiPNPM(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func (s *pnpmSession) renderIntro(opts Options) string {
	if s == nil || s.IntroEmitted {
		return ""
	}
	s.IntroEmitted = true

	icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
	info := semanticColor(opts.SemanticColors.Info, "36")
	code := semanticColor(opts.SemanticColors.Code, "35")
	muted := semanticColor(opts.SemanticColors.Muted, "90")

	scope := s.Scope
	if scope == "" {
		scope = "workspace"
	}
	parts := []string{s.Action}
	parts = append(parts, s.Qualifiers...)

	var out strings.Builder
	fmt.Fprintf(&out, "  %s %s\n",
		wrapANSI(info, icons.Definition),
		wrapANSI("1;"+code, scope),
	)
	fmt.Fprintf(&out, "    %s\n", wrapANSI(muted, strings.Join(parts, " · ")))
	if s.PackagePath != "" {
		fmt.Fprintf(&out, "    %s\n", wrapANSI("2;"+muted, s.PackagePath))
	}
	return out.String()
}

func (s *pnpmSession) renderSummary(opts Options) string {
	if s == nil || s.SummaryEmitted {
		return ""
	}
	s.SummaryEmitted = true

	var out strings.Builder
	out.WriteString(s.renderIntro(opts))

	if s.CorepackVersion != "" {
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(semanticColor(opts.SemanticColors.Info, "36"), "↓"),
			wrapANSI("2", "corepack"),
			"pnpm "+s.CorepackVersion,
		)
	}
	if s.FirstProgress != nil && s.LastProgress != nil {
		renderPNPMDeltaRow(&out, "resolved", s.FirstProgress.Resolved, s.LastProgress.Resolved, opts, false)
		renderPNPMDeltaRow(&out, "reused", s.FirstProgress.Reused, s.LastProgress.Reused, opts, true)
		renderPNPMDeltaRow(&out, "downloaded", s.FirstProgress.Downloaded, s.LastProgress.Downloaded, opts, false)
		renderPNPMDeltaRow(&out, "added", s.FirstProgress.Added, s.LastProgress.Added, opts, true)
	}
	if s.LockfileCurrent {
		icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(semanticColor(opts.SemanticColors.Success, "32"), icons.Success),
			wrapANSI("2", "lockfile"),
			wrapANSI(semanticColor(opts.SemanticColors.Success, "32"), "unchanged"),
		)
	}
	if s.Deprecated > 0 {
		icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(semanticColor(opts.SemanticColors.Warning, "33"), icons.Warning),
			wrapANSI("2", "deprecated"),
			diagnosticCount(s.Deprecated, "dependency"),
		)
	}
	for _, warning := range s.NodeWarnings {
		icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(semanticColor(opts.SemanticColors.Warning, "33"), icons.Warning),
			wrapANSI("2", "node"),
			truncatePNPMText(warning, 68),
		)
	}
	if s.Duration != "" {
		icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(semanticColor(opts.SemanticColors.Success, "32"), icons.Success),
			wrapANSI("1;"+semanticColor(opts.SemanticColors.Success, "32"), "pnpm"),
			dimDockerDuration(s.Duration),
		)
	}
	return out.String()
}

func (s *pnpmSession) flushPending(opts Options) string {
	if s == nil || s.SummaryEmitted {
		return ""
	}
	hasSummary := s.FirstProgress != nil || s.LockfileCurrent || s.Deprecated > 0 || len(s.NodeWarnings) > 0 || s.CorepackVersion != ""
	if !hasSummary {
		return s.renderIntro(opts)
	}
	return s.renderSummary(opts)
}

func renderPNPMDeltaRow(out *strings.Builder, label string, first, last int, opts Options, success bool) {
	valueColor := semanticColor(opts.SemanticColors.Info, "36")
	if success {
		valueColor = semanticColor(opts.SemanticColors.Success, "32")
	}
	value := strconv.Itoa(last)
	if first != last {
		value = wrapANSI("2", strconv.Itoa(first)) + " " + wrapANSI("2", "→") + " " + wrapANSI(valueColor, strconv.Itoa(last))
	} else {
		value = wrapANSI(valueColor, strconv.Itoa(last))
	}
	fmt.Fprintf(out, "       %-12s %s\n", wrapANSI("2", label), value)
}

func truncatePNPMText(value string, maxRunes int) string {
	runes := []rune(strings.TrimSpace(value))
	if maxRunes <= 1 || len(runes) <= maxRunes {
		return string(runes)
	}
	return string(runes[:maxRunes-1]) + "…"
}
