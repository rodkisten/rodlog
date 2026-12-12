// Package rodlog implements streaming output enhancement with conservative tool detection.
package rodlog

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

type Mode string

const (
	Raw       Mode = "raw"
	Enhance   Mode = "enhance"
	Transform Mode = "transform"
)

type Tool string

const (
	Auto       Tool = "auto"
	NPM        Tool = "npm"
	TypeScript Tool = "typescript"
	GCloud     Tool = "gcloud"
	Wrangler   Tool = "wrangler"
	Docker     Tool = "docker"
	Vitest     Tool = "vitest"
	NodeTest   Tool = "node-test"
	Rust       Tool = "rust"
	PNPM       Tool = "pnpm"
	GoCompiler Tool = "go"
	Generic    Tool = "generic"
)

type Level string

type DiagnosticDetail string

const (
	DetailCompact DiagnosticDetail = "compact"
	DetailNormal  DiagnosticDetail = "normal"
	DetailVerbose DiagnosticDetail = "verbose"
)

const (
	Info    Level = "info"
	Warning Level = "warning"
	Error   Level = "error"
	Success Level = "success"
)

type Event struct {
	DiagnosticOccurrence int         `json:"diagnosticOccurrence,omitempty"`
	Semantic             *BuildEvent `json:"semantic,omitempty"`
	Diagnostic           *Diagnostic
	Sequence             uint64
	Tool                 Tool
	Level                Level
	Text                 string
}

type Options struct {
	// OriginColors overrides Chroma origin SGR styles independently of severity.
	OriginColors       map[string]string
	Mode               Mode
	Tool               Tool
	Color              bool
	MaxLine            int
	DockerSeparator    string
	DockerDividerColor string
	DockerColors       DockerColors
	SemanticColors     SemanticColors
	DiagnosticIcons    DiagnosticIcons
	SyntaxTheme        SyntaxTheme
	ASCIISymbols       bool
	Detail             DiagnosticDetail
	ViewportWidth      int
	Links              bool
	LinkEditor         string
	Preset             *SemanticPreset
}

type Renderer interface {
	Render(Event) ([]byte, error)
}

type Engine struct {
	Options  Options
	Renderer Renderer
}

const (
	defaultReadBufferBytes = 32 * 1024
	defaultMaxLineBytes    = 1024 * 1024
	maxCardLines           = 80
	maxCardBytes           = 64 * 1024
)

var ansiPattern = regexp.MustCompile("\x1b\\[[0-9;]*[A-Za-z]")

var toolDetectionOrder = []Tool{
	TypeScript,
	Vitest,
	NodeTest,
	NPM,
	GCloud,
	Wrangler,
	Docker,
}

var toolPatterns = map[Tool][]string{
	NPM:        {"npm err!", "npm warn", "npm error", "npm run", "npm notice"},
	TypeScript: {"error ts", "warning ts", "tsc ", ".tsx(", ".ts(", ".mts(", ".cts(", "found 1 error in", " errors in "},
	GCloud:     {"gcloud ", "error: (gcloud", "warning: (gcloud", "updated property", "deploying container"},
	Wrangler:   {"wrangler ", "cloudflare", "workers.dev", "wrangler.toml", "wrangler.jsonc", "✘ [error]", "▲ [warning]"},
	Docker:     {"docker ", "step 1/", "=> [", "dockerfile:", "exporting layers", "writing image", "error: failed to solve:"},
	Vitest:     {"vitest ", "vitest run", "❯ ", "test files ", "tests  ", "fail  "},
	NodeTest:   {"node --test", "✖ tests ", "ℹ tests ", "✖ failing tests:", "not ok "},
}

func Detect(s string) Tool {
	if parseRolldownDiagnostic(s) != nil {
		return Rolldown
	}
	if event := ParseBuildEvent(s); event != nil {
		if strings.HasPrefix(event.Kind, "cloudflare.") {
			return Wrangler
		}
		if strings.HasPrefix(event.Kind, "build.") {
			return BuildLog
		}
	}
	if parseRustDiagnostic(s) != nil {
		return Rust
	}
	if isPNPMOutput(s) {
		return PNPM
	}
	if goDiagnostic.MatchString(strings.TrimSpace(ansi.Strip(s))) {
		return GoCompiler
	}
	if m := buildKitHeader.FindStringSubmatch(s); m != nil {
		if buildKitInstruction.MatchString(m[3]) || strings.HasPrefix(m[2], "internal") {
			return Docker
		}
	}
	if buildKitStatus.MatchString(s) ||
		buildKitLegacyHeader.MatchString(s) ||
		buildKitSolveError.MatchString(s) ||
		dockerComposeLine.MatchString(s) ||
		dockerComposeLifecycle.MatchString(s) {
		return Docker
	}

	lower := strings.ToLower(ansi.Strip(s))
	for _, tool := range toolDetectionOrder {
		for _, token := range toolPatterns[tool] {
			if strings.Contains(lower, token) {
				return tool
			}
		}
	}
	return Generic
}

func Classify(s string) Level {
	if diagnostic := parseRolldownDiagnostic(s); diagnostic != nil {
		return diagnostic.Level
	}
	if event := ParseBuildEvent(s); event != nil {
		return event.Level
	}
	return classifyPlain(s)
}

func classifyPlain(s string) Level {
	lower := strings.ToLower(ansi.Strip(s))
	hasZeroErrors := strings.Contains(lower, "0 errors") || strings.Contains(lower, "no errors")

	switch {
	case (!hasZeroErrors && strings.Contains(lower, "error")),
		strings.Contains(lower, "npm err!"),
		strings.Contains(lower, "failed"),
		strings.Contains(lower, "fatal"),
		strings.Contains(lower, "panic:"),
		strings.Contains(lower, "✘"),
		strings.Contains(lower, "✖"):
		return Error

	case strings.Contains(lower, "warn"),
		strings.Contains(lower, "deprecated"),
		strings.Contains(lower, "▲"):
		return Warning

	case strings.Contains(lower, "success"),
		strings.Contains(lower, "passed"),
		strings.Contains(lower, "healthy"),
		strings.Contains(lower, "done"),
		strings.Contains(lower, "✔"),
		strings.Contains(lower, "✓"):
		return Success

	default:
		return Info
	}
}

func New(opts Options) *Engine {
	if opts.Detail == "" {
		opts.Detail = DetailNormal
	}
	if opts.Mode == "" {
		opts.Mode = Enhance
	}
	if opts.Tool == "" {
		opts.Tool = Auto
	}
	if opts.MaxLine <= 0 {
		opts.MaxLine = defaultMaxLineBytes
	}
	return &Engine{Options: opts}
}

func (e *Engine) Process(ctx context.Context, src io.Reader, dst io.Writer) error {
	if e.Options.Mode == Raw {
		_, err := io.Copy(dst, src)
		return err
	}

	sp := newStreamProcessor(e.Options, e.Renderer, dst)
	if e.Options.Detail == DetailCompact && e.Options.Mode == Transform && e.Renderer == nil {
		return sp.processTimed(ctx, src)
	}
	reader := bufio.NewReaderSize(src, defaultReadBufferBytes)

	for {
		if err := ctx.Err(); err != nil {
			_ = sp.flushAll()
			return err
		}

		line, readErr := reader.ReadSlice('\n')
		if readErr == bufio.ErrBufferFull {
			readErr = nil
		}

		if len(line) > 0 {
			if err := sp.processLine(line); err != nil {
				return err
			}
		}

		if readErr == io.EOF {
			if err := sp.flushAll(); err != nil {
				return err
			}
			return sp.writeSummary()
		}
		if readErr != nil {
			return readErr
		}
	}
}

type streamProcessor struct {
	cloudflareAssets cloudflareAssetGroup

	cloudflarePretty cloudflarePrettyBuffer

	cloudflarePolling cloudflarePolling

	cloudflareConnections map[string]map[string]bool

	opts     Options
	renderer Renderer
	dst      io.Writer

	seq         uint64
	currentTool Tool

	counts    map[Level]int
	logCounts map[Level]int
	seen      map[string]int
	grouped   map[string]map[Level]int
	lastGroup string

	buildSteps *dockerBuildSteps

	npmLines []string
	npmBytes int

	diagLines              []string
	diagBytes              int
	diagTool               Tool
	jsonLines              []string
	jsonBytes              int
	progress               map[progressKey]*progressGroup
	progressOrder          []progressKey
	lifecycle              lifecycleTracker
	surface                progressSurface
	spacing                prismSpacing
	goTree                 goTestTree
	vitestAssertion        []string
	vitestAssertionBytes   int
	tapAssertion           []string
	tapAssertionBytes      int
	testSummary            prismTestSummary
	rustText               []string
	rustTextBytes          int
	pythonTrace            []string
	pythonTraceBytes       int
	packageProgressPending string
	packageTree            []string
	packageTreeBytes       int
}

func newStreamProcessor(opts Options, renderer Renderer, dst io.Writer) *streamProcessor {
	steps := newDockerBuildSteps()
	steps.opts = opts
	if colors, err := ParseDockerColors(opts.DockerColors); err == nil {
		steps.colors = colors
	}
	if opts.DockerSeparator != "" {
		steps.separator = opts.DockerSeparator
	}

	return &streamProcessor{
		opts:        opts,
		renderer:    renderer,
		dst:         dst,
		currentTool: Generic,
		counts:      map[Level]int{Error: 0, Warning: 0},
		logCounts:   make(map[Level]int),
		seen:        make(map[string]int),
		grouped:     make(map[string]map[Level]int),
		buildSteps:  steps,
	}
}

func (sp *streamProcessor) isDefaultColoredTransform() bool {
	return sp.opts.Color && sp.opts.Mode == Transform && sp.renderer == nil
}

func (sp *streamProcessor) flushAll() error {
	if err := sp.flushCloudflarePretty(); err != nil {
		return err
	}

	if err := sp.flushCloudflareAssets(); err != nil {
		return err
	}

	if err := sp.flushCloudflarePolling(); err != nil {
		return err
	}

	if err := sp.flushPackageTree(); err != nil {
		return err
	}
	if err := sp.flushPackageProgress(); err != nil {
		return err
	}
	if err := sp.flushPythonTrace(); err != nil {
		return err
	}
	if err := sp.flushRustText(); err != nil {
		return err
	}
	if err := sp.flushTAPAssertion(); err != nil {
		return err
	}
	if err := sp.flushVitestAssertion(); err != nil {
		return err
	}
	if err := sp.flushProgress(); err != nil {
		return err
	}
	if err := sp.flushJSON(); err != nil {
		return err
	}
	if err := sp.flushNPM(); err != nil {
		return err
	}
	if err := sp.flushDiagnostic(); err != nil {
		return err
	}
	if sp.buildSteps != nil {
		if pending := sp.buildSteps.flushPending(); pending != "" {
			if _, err := io.WriteString(sp.dst, pending); err != nil {
				return err
			}
		}
	}
	return nil
}

func (sp *streamProcessor) flushNPM() error {
	if len(sp.npmLines) == 0 {
		return nil
	}
	lines := sp.npmLines
	sp.npmLines = nil
	sp.npmBytes = 0

	if sp.isDefaultColoredTransform() {
		return sp.emitPrism(renderPrismNPMCard(lines, sp.opts))
	}
	_, err := io.WriteString(sp.dst, strings.Join(lines, ""))
	return err
}

func (sp *streamProcessor) flushDiagnostic() error {
	if len(sp.diagLines) == 0 {
		return nil
	}
	lines := sp.diagLines
	sp.diagLines = nil
	sp.diagBytes = 0

	if sp.opts.Preset != nil && sp.opts.Preset.Diagnostics.Card.Enabled {
		card := RenderDiagnosticCard(ParseDiagnosticCard(sp.diagTool, lines), sp.opts)
		_, err := io.WriteString(sp.dst, card)
		return err
	}
	_, err := io.WriteString(sp.dst, strings.Join(lines, ""))
	return err
}

func (sp *streamProcessor) processLine(rawLine []byte) error {
	sp.seq++
	text := string(rawLine)

	if len(sp.jsonLines) == 0 {
		if handled, err := sp.bufferCloudflarePretty(text); handled || err != nil {
			return err
		}
	}

	if err := sp.flushCloudflareAssets(); err != nil {
		return err
	}

	if len(sp.jsonLines) == 0 &&
		strings.TrimSpace(text) != "{" &&
		strings.TrimSpace(text) != "[" {
		if handled, err := sp.bufferCloudflarePolling(text); handled || err != nil {
			return err
		}
	}

	if sp.tryBufferNPMLine(text) {
		return nil
	}
	if err := sp.flushNPM(); err != nil {
		return fmt.Errorf("write npm card: %w", err)
	}

	buffered, err := sp.tryBufferDiagnosticCardLine(text)
	if err != nil {
		return err
	}
	if buffered {
		return nil
	}
	if err := sp.flushDiagnostic(); err != nil {
		return fmt.Errorf("write diagnostic card: %w", err)
	}

	if handled, err := sp.bufferPackageTree(text); handled || err != nil {
		return err
	}
	if handled, err := sp.bufferPackageProgress(text); handled || err != nil {
		return err
	}
	if handled, err := sp.bufferPythonTrace(text); handled || err != nil {
		return err
	}
	if handled, err := sp.bufferRustText(text); handled || err != nil {
		return err
	}
	if handled, err := sp.bufferTAPAssertion(text); handled || err != nil {
		return err
	}
	if handled, err := sp.bufferVitestAssertion(text); handled || err != nil {
		return err
	}
	if handled, err := sp.bufferJSON(text); handled || err != nil {
		return err
	}

	// Known BuildKit steps own their children before generic aggregation.
	if !sp.shouldFormatDockerStep(text) {
		if handled, err := sp.aggregateProgress(text); handled || err != nil {
			return err
		}
	}

	event := AnalyzeLine(text, sp.opts.Tool, sp.currentTool)
	sp.currentTool = event.Tool
	sp.testSummary.observe(text, event.Tool)
	event.Sequence = sp.seq

	if sp.isDefaultColoredTransform() &&
		event.Semantic != nil &&
		event.Semantic.Kind == "cloudflare.connected" {
		return sp.renderCloudflareConnection(event.Semantic)
	}

	if event.Diagnostic == nil {
		if level, ok := explicitLogLevel(text); ok {
			sp.logCounts[level]++
		}
	}

	if sp.shouldFormatDockerStep(text) {
		if formatted, ok := sp.buildSteps.format(text); ok {
			if _, writeErr := io.WriteString(sp.dst, formatted); writeErr != nil {
				return fmt.Errorf("write Docker step: %w", writeErr)
			}
			return nil
		}
	}

	if sp.isDefaultColoredTransform() && event.Diagnostic == nil && !ansiPattern.MatchString(text) {
		if rendered, ok := renderPrismPackages(text, event.Tool, sp.opts); ok {
			return sp.emitPrism(rendered)
		}
	}
	if sp.isDefaultColoredTransform() && (event.Tool == NodeTest || sp.testSummary.tapActive) && event.Diagnostic == nil && !ansiPattern.MatchString(text) {
		if rendered, ok := renderPrismTAP(text, sp.opts); ok {
			return sp.emitPrism(rendered)
		}
	}
	if sp.isDefaultColoredTransform() && event.Tool == Vitest && !ansiPattern.MatchString(text) {
		if rendered, ok := renderPrismVitestResult(text, sp.opts); ok {
			return sp.emitPrism(rendered)
		}
	}

	if sp.isDefaultColoredTransform() && (event.Tool == GoCompiler || goPackageResult.MatchString(strings.TrimRight(text, "\r\n")) || ((strings.TrimSpace(text) == "PASS" || strings.TrimSpace(text) == "FAIL") && sp.goTree.active != nil)) && !ansiPattern.MatchString(text) {
		if rendered, ok := renderGoPackageResult(text, sp.opts); ok {
			return sp.emitPrism(rendered)
		}
	}
	if sp.isDefaultColoredTransform() && event.Diagnostic == nil && !ansiPattern.MatchString(text) {
		if rendered, ok := sp.goTree.render(text, sp.opts); ok {
			return sp.emitPrism(rendered)
		}
	}

	if event.Diagnostic != nil {
		if event.Tool != Vitest && event.Tool != NodeTest {
			event.DiagnosticOccurrence = sp.recordDiagnostic(event.Diagnostic)
		}
		if sp.isDefaultColoredTransform() {
			skip, groupErr := sp.trackDiagnosticGroup(event.Diagnostic)
			if groupErr != nil {
				return groupErr
			}
			if skip {
				return nil
			}
		}
	}

	var out []byte
	var renderErr error
	if sp.renderer != nil {
		out, renderErr = sp.renderer.Render(event)
	} else {
		out = Render(event, sp.opts)
	}
	if renderErr != nil {
		out = rawLine
	}

	if sp.isDefaultColoredTransform() && renderErr == nil {
		out = sp.spacing.apply(out)
	}
	if _, writeErr := sp.dst.Write(out); writeErr != nil {
		return fmt.Errorf("write output: %w", writeErr)
	}
	return nil
}

func (sp *streamProcessor) tryBufferNPMLine(text string) bool {
	if !sp.isDefaultColoredTransform() {
		return false
	}
	isNPM := sp.opts.Tool == NPM || (sp.opts.Tool == Auto && (len(sp.npmLines) > 0 || sp.currentTool == NPM || Detect(text) == NPM))
	if !isNPM {
		return false
	}

	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "npm ERR!") && !strings.HasPrefix(trimmed, "npm error") {
		return false
	}
	if len(sp.npmLines) >= maxCardLines || sp.npmBytes+len(text) > maxCardBytes {
		return false
	}

	sp.npmLines = append(sp.npmLines, text)
	sp.npmBytes += len(text)
	return true
}

func (sp *streamProcessor) tryBufferDiagnosticCardLine(text string) (bool, error) {
	if !sp.isDefaultColoredTransform() || sp.opts.Preset == nil || !sp.opts.Preset.Diagnostics.Card.Enabled {
		return false, nil
	}

	candidate := sp.opts.Tool
	if candidate == Auto {
		candidate = sp.currentTool
		if detected := Detect(text); detected != Generic {
			candidate = detected
		}
	}
	if candidate != GCloud && candidate != Wrangler {
		return false, nil
	}

	clean := strings.TrimSpace(text)
	start := (candidate == GCloud && strings.HasPrefix(clean, "ERROR:")) ||
		(candidate == Wrangler && (strings.Contains(clean, "[ERROR]") || strings.HasPrefix(clean, "ERROR:")))

	if start {
		if err := sp.flushDiagnostic(); err != nil {
			return false, err
		}
		sp.diagTool = candidate
		sp.diagLines = []string{text}
		sp.diagBytes = len(text)
		return true, nil
	}

	isIndented := strings.HasPrefix(text, " ") || strings.HasPrefix(text, "\t")
	isWranglerHint := candidate == Wrangler && (strings.Contains(strings.ToLower(clean), "authenticated") || strings.Contains(clean, "wrangler login"))
	continuation := len(sp.diagLines) > 0 && sp.diagTool == candidate && (isIndented || isWranglerHint)

	if continuation && len(sp.diagLines) < maxCardLines && sp.diagBytes+len(text) <= maxCardBytes {
		sp.diagLines = append(sp.diagLines, text)
		sp.diagBytes += len(text)
		return true, nil
	}

	return false, nil
}

func (sp *streamProcessor) shouldFormatDockerStep(text string) bool {
	if sp.renderer != nil || !sp.opts.Color || sp.opts.Mode == Raw {
		return false
	}
	if sp.currentTool == Docker || buildKitHeader.MatchString(text) || buildKitFinalError.MatchString(text) || buildKitSolveError.MatchString(text) {
		return true
	}
	if m := buildKitChild.FindStringSubmatch(text); m != nil && sp.buildSteps.numbers[m[1]] > 0 {
		return true
	}
	return false
}

func diagnosticKey(diag *Diagnostic) string {
	return fmt.Sprintf("%s:%s:%s:%d:%d:%s:%s", diag.Tool, diag.Level, diag.File, diag.Line, diag.Column, diag.Code, diag.Message)
}

func (sp *streamProcessor) recordDiagnostic(diag *Diagnostic) int {
	key := diagnosticKey(diag)
	sp.seen[key]++
	return sp.seen[key]
}

func (sp *streamProcessor) trackDiagnosticGroup(diag *Diagnostic) (skip bool, err error) {
	if sp.seen[diagnosticKey(diag)] > 1 {
		return true, nil
	}
	sp.counts[diag.Level]++

	group := diag.File
	if group == "" {
		group = string(diag.Tool)
	}
	displayGroup := diag.DisplayFile
	if displayGroup == "" {
		displayGroup = group
	}
	if sp.grouped[group] == nil {
		sp.grouped[group] = make(map[Level]int)
	}
	sp.grouped[group][diag.Level]++

	if group != sp.lastGroup {
		if _, writeErr := fmt.Fprintf(sp.dst, "\n\x1b[1;36m▸ %s\x1b[0m\n", fileHyperlink(group, 0, 0, sp.opts)); writeErr != nil {
			return false, writeErr
		}
		sp.lastGroup = group
	}
	return false, nil
}

func (sp *streamProcessor) writeSummary() error {
	if !sp.isDefaultColoredTransform() {
		return nil
	}

	if summary := sp.testSummary.render(sp.opts); summary != "" {
		if _, err := io.WriteString(sp.dst, summary); err != nil {
			return err
		}
	}
	if sp.counts[Error]+sp.counts[Warning] > 0 {
		if _, err := io.WriteString(sp.dst, prismDiagnosticSummary(sp.opts, sp.counts[Error], sp.counts[Warning], len(sp.grouped))); err != nil {
			return err
		}
	}
	if sp.logCounts[Error]+sp.logCounts[Warning] > 0 {
		_, err := io.WriteString(sp.dst, prismLogSummary(sp.opts, sp.logCounts))
		return err
	}
	return nil
}

func Render(ev Event, opts Options) []byte {
	if opts.Mode == Raw {
		return []byte(ev.Text)
	}
	if !opts.Color {
		if opts.Mode == Transform && ev.Diagnostic == nil {
			if pretty, ok := renderJSONObject(ev.Text, opts); ok {
				return []byte(pretty)
			}
		}
		return []byte(ev.Text)
	}

	finalize := func(value string) []byte {
		return []byte(wrapViewport(decorateRenderedDurations(value, opts), opts.ViewportWidth))
	}

	text := ev.Text
	hasExistingANSI := ansiPattern.MatchString(text)

	if ev.Diagnostic != nil && opts.Mode == Transform && !hasExistingANSI {
		return finalize(string(renderLinkedDiagnostic(ev.Diagnostic, opts)))
	}
	if hasExistingANSI {
		return finalize(text)
	}

	if opts.Mode == Transform {
		if rendered, ok := renderCloudflareTail(ev.Semantic, opts); ok {
			return finalize(rendered)
		}
		if strings.HasPrefix(strings.TrimSpace(text), "[") && json.Valid([]byte(text)) {
			if table, ok := renderDataTable(strings.TrimSpace(text), opts); ok {
				return finalize(strings.TrimRight(table, "\r\n") + "\n")
			}
		}
		if colored, ok := renderJSONObject(text, opts); ok {
			return finalize(colored)
		}
	}

	if ev.Tool == Docker {
		if colored, ok := highlightDockerWithColors(text, opts.SemanticColors); ok {
			return finalize(colored)
		}
	}
	if ev.Tool == PNPM {
		if colored, ok := highlightPNPM(text, opts); ok {
			return finalize(colored)
		}
	}

	trimmedRight := strings.TrimRight(text, "\r\n")
	lineEnding := text[len(trimmedRight):]

	if prefix, command, ok := splitDisplayedCommand(trimmedRight); ok {
		highlighted := highlightShellCommandAST(command, opts)
		return finalize(prefix + renderCommandSurface(highlighted, opts) + lineEnding)
	}

	lang := opts.SyntaxTheme.Lexer
	if lang == "" {
		lang = syntaxLanguage(text)
	}
	if lang != "" {
		if colored, err := SyntaxHighlightWithTheme(trimmedRight, lang, opts.SyntaxTheme); err == nil {
			return finalize(colored + lineEnding)
		}
	}

	if opts.Preset != nil && isPresetSupportedTool(ev.Tool) {
		if IsStepLine(text, ev.Tool, *opts.Preset) {
			return finalize("\x1b[2;3m" + trimmedRight + "\x1b[0m" + lineEnding)
		}
		if colored := HighlightWithPreset(text, ev.Tool, *opts.Preset, opts.SemanticColors); colored != text {
			return finalize(colored)
		}
	}

	if opts.Mode == Transform {
		if rendered, ok := renderPrismGoTest(text, opts); ok {
			return finalize(rendered)
		}
		if rendered, ok := renderPrismBuild(text, opts); ok {
			return finalize(rendered)
		}
	}

	if highlighted := highlightLineWithColors(text, opts.SemanticColors); highlighted != text {
		if opts.Mode == Transform {
			highlighted = layoutSeverityBadge(highlighted)
		}
		return finalize(highlighted)
	}

	color := resolveLevelColor(ev.Level, opts.SemanticColors)
	if color == "" {
		return finalize(text)
	}

	return finalize("\x1b[" + color + "m" + trimmedRight + "\x1b[0m" + lineEnding)
}

func isPresetSupportedTool(tool Tool) bool {
	switch tool {
	case GCloud, Wrangler, Docker, TypeScript, PNPM:
		return true
	default:
		return false
	}
}

func resolveLevelColor(level Level, colors SemanticColors) string {
	switch level {
	case Error:
		return semanticColor(colors.Error, "31")
	case Warning:
		return semanticColor(colors.Warning, "33")
	case Success:
		return semanticColor(colors.Success, "32")
	default:
		return ""
	}
}
