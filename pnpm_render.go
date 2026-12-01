package rodlog

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

var (
	pnpmProgress         = regexp.MustCompile(`^Progress:\s+resolved\s+(\d+),\s+reused\s+(\d+),\s+downloaded\s+(\d+),\s+added\s+(\d+)(?:,\s+done)?$`)
	pnpmPackages         = regexp.MustCompile(`^Packages:\s+([+-]\d+).*$`)
	pnpmDone             = regexp.MustCompile(`^Done in\s+([^\s]+)(?:\s+using\s+pnpm(?:\s+v?[^\s]+)?)?$`)
	pnpmScope            = regexp.MustCompile(`^Scope:\s+(.+)$`)
	pnpmDeprecated       = regexp.MustCompile(`^(?:WARN\s+)?(\d+)\s+deprecated subdependencies found$`)
	pnpmCorepackDownload = regexp.MustCompile(`^!\s+Corepack is about to download\s+(.*/pnpm-([^/]+)\.tgz)$`)
	pnpmLifecycle        = regexp.MustCompile(`^>\s+(@[^@\s]+/[^@\s]+|[^@\s]+)@([^\s]+)\s+([^\s]+)\s+(.+)$`)
	pnpmNodeDeprecation  = regexp.MustCompile(`^\(node:\d+\)\s+\[(DEP\d+)\]\s+DeprecationWarning:\s*(.+)$`)
)

var pnpmContextPrefixes = []string{
	"Lockfile is up to date",
	"Packages are copied from the content-addressable store",
	"Content-addressable store is at:",
	"Virtual store is at:",
	"Issues with peer dependencies found",
	"Skipped build scripts:",
}

func isPNPMOutput(input string) bool {
	return isCleanPNPMOutput(stripANSITrimmed(input))
}

// isCleanPNPMOutput expects a normalized line, avoiding repeated ANSI parsing.
func isCleanPNPMOutput(line string) bool {
	if line == "" {
		return false
	}
	if pnpmDiagnostic.MatchString(line) ||
		pnpmProgress.MatchString(line) ||
		pnpmPackages.MatchString(line) ||
		pnpmDone.MatchString(line) ||
		pnpmScope.MatchString(line) {
		return true
	}
	for _, prefix := range pnpmContextPrefixes {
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
	trimmedRight := strings.TrimRight(input, "\r\n")
	ending := input[len(trimmedRight):]
	line := stripANSITrimmed(trimmedRight)
	if !isCleanPNPMOutput(line) {
		return "", false
	}

	colors := opts.SemanticColors
	icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)

	info := semanticColor(colors.Info, "36")
	success := semanticColor(colors.Success, "32")
	warning := semanticColor(colors.Warning, "33")
	muted := semanticColor(colors.Muted, "2")

	if m := pnpmProgress.FindStringSubmatch(line); m != nil {
		parts := []string{
			wrapANSI(muted, "resolved") + " " + wrapANSI(info, m[1]),
			wrapANSI(muted, "· reused") + " " + wrapANSI(success, m[2]),
			wrapANSI(muted, "· downloaded") + " " + wrapANSI(info, m[3]),
			wrapANSI(muted, "· added") + " " + wrapANSI(success, m[4]),
		}
		return pnpmPrefix(info, opts, includeTool) + strings.Join(parts, " ") + ending, true
	}
	if m := pnpmPackages.FindStringSubmatch(line); m != nil {
		return pnpmPrefix(info, opts, includeTool) + wrapANSI(success, "packages "+m[1]) + ending, true
	}
	if m := pnpmDone.FindStringSubmatch(line); m != nil {
		return pnpmStatusPrefix(success, icons.Success, includeTool) +
			wrapANSI(success, icons.Success+" done") + " " + renderDuration(m[1], opts) + ending, true
	}
	if m := pnpmScope.FindStringSubmatch(line); m != nil {
		return pnpmPrefix(info, opts, includeTool) + wrapANSI(muted, "scope") + " " + m[1] + ending, true
	}
	if strings.HasPrefix(line, "Lockfile is up to date") {
		return pnpmStatusPrefix(success, icons.Success, includeTool) +
			wrapANSI(success, icons.Success+" "+line) + ending, true
	}
	if strings.HasPrefix(line, "Issues with peer dependencies found") {
		return pnpmStatusPrefix(warning, icons.Warning, includeTool) +
			wrapANSI(warning, icons.Warning+" "+line) + ending, true
	}
	if m := pnpmDiagnostic.FindStringSubmatch(line); m != nil {
		level := warning
		symbol := icons.Warning
		if strings.HasPrefix(m[1], "ERR_") {
			level = semanticColor(colors.Error, "31")
			symbol = icons.Error
		}
		return pnpmStatusPrefix(level, symbol, includeTool) +
			wrapANSI(level, symbol+" "+m[1]) + "  " + m[2] + ending, true
	}

	// Store and deployment chatter is useful context but should stay quiet.
	return pnpmPrefix(info, opts, includeTool) + wrapANSI(muted, line) + ending, true
}

func pnpmStatusPrefix(color, symbol string, includeTool bool) string {
	if !includeTool {
		return ""
	}
	return wrapANSI(color, symbol+" pnpm") + "  "
}

func pnpmPrefix(color string, opts Options, includeTool bool) string {
	if !includeTool {
		return ""
	}
	return wrapANSI(color, toolLabel(PNPM, opts)) + "  "
}

func pnpmProgressCount(input string) int {
	m := pnpmProgress.FindStringSubmatch(stripANSITrimmed(input))
	if m == nil {
		return 0
	}
	return atoiPNPM(m[1])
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
	if len(source) >= 4 && strings.EqualFold(source[:4], "RUN ") {
		source = strings.TrimSpace(source[4:])
	}

	if analysis, err := AnalyzeShell(source, "sh"); err == nil {
		for _, cmd := range analysis.Commands {
			if cmd.Tool != PNPM {
				continue
			}
			s.absorbCommand(cmd.Args)
			break
		}
	}

	if s.Action == "" {
		for _, token := range strings.Fields(source) {
			if isPNPMAction(token) {
				s.Action = token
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
		case arg == "--frozen-lockfile",
			arg == "--ignore-scripts",
			arg == "--offline",
			arg == "--prefer-offline":
			s.addQualifier(strings.TrimPrefix(arg, "--"))
		case isPNPMAction(arg) && s.Action == "":
			s.Action = arg
		}
	}
}

func normalizePNPMScope(scope string) string {
	return strings.TrimSuffix(strings.TrimSpace(scope), "...")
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
	s.Qualifiers = appendUniqueString(s.Qualifiers, value)
}

func (s *pnpmSession) consume(body string, opts Options) (string, bool) {
	if s == nil {
		return "", false
	}
	line := stripANSITrimmed(body)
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
			Resolved:   atoiPNPM(match[1]),
			Reused:     atoiPNPM(match[2]),
			Downloaded: atoiPNPM(match[3]),
			Added:      atoiPNPM(match[4]),
		}
		if s.FirstProgress == nil {
			first := snapshot
			s.FirstProgress = &first
		}
		last := snapshot
		s.LastProgress = &last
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

func stripANSITrimmed(value string) string {
	// Scan bytes rather than runes: terminal controls may be raw C1 bytes.
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || (value[i] >= 0x7f && value[i] <= 0x9f) {
			return strings.TrimSpace(ansi.Strip(value))
		}
	}
	return strings.TrimSpace(value)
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

	parts := make([]string, 0, 1+len(s.Qualifiers))
	parts = append(parts, s.Action)
	parts = append(parts, s.Qualifiers...)

	var out strings.Builder
	fmt.Fprintf(&out, "  %s %s\n", wrapANSI(info, icons.Definition), wrapANSI("1;"+code, scope))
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

	icons := resolveDiagnosticIcons(opts.DiagnosticIcons, !opts.ASCIISymbols)
	info := semanticColor(opts.SemanticColors.Info, "36")
	success := semanticColor(opts.SemanticColors.Success, "32")
	warning := semanticColor(opts.SemanticColors.Warning, "33")

	var out strings.Builder
	out.WriteString(s.renderIntro(opts))

	if s.CorepackVersion != "" {
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(info, "↓"),
			wrapANSI("2", "corepack"), "pnpm "+s.CorepackVersion)
	}
	if s.FirstProgress != nil && s.LastProgress != nil {
		renderPNPMDeltaRow(&out, "resolved", s.FirstProgress.Resolved, s.LastProgress.Resolved, opts, false)
		renderPNPMDeltaRow(&out, "reused", s.FirstProgress.Reused, s.LastProgress.Reused, opts, true)
		renderPNPMDeltaRow(&out, "downloaded", s.FirstProgress.Downloaded, s.LastProgress.Downloaded, opts, false)
		renderPNPMDeltaRow(&out, "added", s.FirstProgress.Added, s.LastProgress.Added, opts, true)
	}
	if s.LockfileCurrent {
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(success, icons.Success),
			wrapANSI("2", "lockfile"), wrapANSI(success, "unchanged"))
	}
	if s.Deprecated > 0 {
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(warning, icons.Warning),
			wrapANSI("2", "deprecated"), diagnosticCount(s.Deprecated, "dependency"))
	}
	for _, nodeWarn := range s.NodeWarnings {
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(warning, icons.Warning),
			wrapANSI("2", "node"), truncatePNPMText(nodeWarn, 68))
	}
	if s.Duration != "" {
		fmt.Fprintf(&out, "    %s  %-12s %s\n",
			wrapANSI(success, icons.Success),
			wrapANSI("1;"+success, "pnpm"),
			renderDuration(s.Duration, opts))
	}
	return out.String()
}

func (s *pnpmSession) flushPending(opts Options) string {
	if s == nil || s.SummaryEmitted {
		return ""
	}
	hasSummary := s.FirstProgress != nil ||
		s.LockfileCurrent ||
		s.Deprecated > 0 ||
		len(s.NodeWarnings) > 0 ||
		s.CorepackVersion != ""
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
	value := wrapANSI(valueColor, strconv.Itoa(last))
	if first != last {
		value = wrapANSI("2", strconv.Itoa(first)) + " " + wrapANSI("2", "→") + " " + value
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
