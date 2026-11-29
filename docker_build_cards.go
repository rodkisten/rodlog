package rodlog

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const (
	composeMaxServiceWidth    = 24
	dockerMaxVisualDepth      = 2
)

var (
	buildKitHeader         = regexp.MustCompile(`^#(\d+)\s+\[([^\]]+)\]\s+(.+?)(?:\r?\n)?$`)
	buildKitLegacyHeader   = regexp.MustCompile(`^Step\s+(\d+)/(\d+)\s*:\s*(.+?)(?:\r?\n)?$`)
	buildKitStatus         = regexp.MustCompile(`^#(\d+)\s+(DONE|CACHED|ERROR|FINISHED)([^\r\n]*)(?:\r?\n)?$`)
	buildKitChild          = regexp.MustCompile(`^#(\d+)\s+(?:(\d+(?:\.\d+)?)\s+)?(.+?)(?:\r?\n)?$`)
	buildKitFinalError     = regexp.MustCompile(`(?i)^STEP\s+(\d+)\s+ERROR:\s*(.+?)(?:\r?\n)?$`)
	buildKitSolveError     = regexp.MustCompile(`^ERROR:\s+(failed to solve:.+?)(?:\r?\n)?$`)
	buildKitLegacyChild    = regexp.MustCompile(`^\s*--->\s+(.+?)(?:\r?\n)?$`)
	buildKitLegacySuccess  = regexp.MustCompile(`^(Successfully\s+(?:built|tagged))\s+(.+?)(?:\r?\n)?$`)
	buildKitInstruction    = regexp.MustCompile(`(?i)^(?:RUN|COPY|ADD|FROM|WORKDIR|ENV|ARG|CMD|ENTRYPOINT|USER|EXPOSE|LABEL|HEALTHCHECK|SHELL|VOLUME|ONBUILD|STOPSIGNAL|MAINTAINER)\b`)
	buildKitFraction       = regexp.MustCompile(`(?:^|\s)(\d+)/(\d+)(?:\]|\s|$)`)
	dockerComposeLine      = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9_.-]*[-_]\d+)\s+[|│]\s?(.*?)(?:\r?\n)?$`)
	dockerComposeLifecycle = regexp.MustCompile(`^\s*([✔⠿⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏+-])\s+(Container|Network|Volume)\s+(\S+)\s+(\S+)(?:\r?\n)?$`)
	dockerComposeExit      = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9_.-]*[-_]\d+)\s+exited with code\s+(\d+)(?:\r?\n)?$`)
)

var composePalette = []lipgloss.Color{
	lipgloss.Color("39"),
	lipgloss.Color("42"),
	lipgloss.Color("214"),
	lipgloss.Color("141"),
	lipgloss.Color("45"),
	lipgloss.Color("204"),
	lipgloss.Color("114"),
	lipgloss.Color("220"),
}

var (
	dockerFinalErrorStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("9"))
	dockerChildLabelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("63"))
	dockerTreeBranchStyle   = lipgloss.NewStyle().Faint(true)
	dockerStatusStepStyle   = lipgloss.NewStyle().Faint(true)
	dockerSuccessBadgeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	composePipeStyle        = lipgloss.NewStyle().Faint(true)
	composeExitOKStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	composeExitErrStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("9"))
)

const (
	defaultStepSeparatorWidth = 36
	composeMaxServiceWidth    = 24
)

// Package-level compiled regular expressions.
// In Go, regexp.MustCompile should ALWAYS be called at package initialization time,
// never inside functions/methods, because compiling regexes at runtime is expensive.
var (
	// --- Docker BuildKit & Classic Builder patterns ---

	// Matches modern BuildKit step headers, including multi-stage and cross-platform builds:
	// e.g. "#7 [4/4] RUN npm ci" or "#12 [linux/amd64 builder 2/5] COPY . ."
	buildKitHeader = regexp.MustCompile(`^#(\d+)\s+\[([^\]]+)\]\s+(.+?)(?:\r?\n)?$`)

	// Matches classic Docker builder step headers:
	// e.g. "Step 1/5 : FROM node:22-alpine"
	buildKitLegacyHeader = regexp.MustCompile(`^Step\s+(\d+)/(\d+)\s*:\s*(.+?)(?:\r?\n)?$`)

	// Matches BuildKit lifecycle status lines:
	// e.g. "#7 DONE 1.4s", "#7 CACHED", "#7 ERROR: process ... did not complete"
	buildKitStatus = regexp.MustCompile(`^#(\d+)\s+(DONE|CACHED|ERROR|FINISHED)([^\r\n]*)(?:\r?\n)?$`)

	// Matches BuildKit progress/log lines belonging to an active step ID:
	// e.g. "#7 0.452 added 120 packages in 2s" or "#7 sha256:9f86d08..."
	buildKitChild = regexp.MustCompile(`^#(\d+)\s+(?:(\d+(?:\.\d+)?)\s+)?(.+?)(?:\r?\n)?$`)

	// Matches BuildKit summary error lines at the end of a failed build:
	// e.g. "STEP 3 ERROR: executor failed running [/bin/sh -c npm test]"
	buildKitFinalError = regexp.MustCompile(`(?i)^STEP\s+(\d+)\s+ERROR:\s*(.+?)(?:\r?\n)?$`)

	// Matches top-level BuildKit solver errors (e.g. "ERROR: failed to solve: ...").
	buildKitSolveError = regexp.MustCompile(`^ERROR:\s+(failed to solve:.+?)(?:\r?\n)?$`)

	// Matches legacy Docker builder intermediate markers:
	// e.g. " ---> Using cache", " ---> Running in a1b2c3d4e5f6", " ---> 9f86d081884c"
	buildKitLegacyChild = regexp.MustCompile(`^\s*--->\s+(.+?)(?:\r?\n)?$`)

	// Matches final legacy Docker builder completion messages:
	// e.g. "Successfully built 9f86d081884c" or "Successfully tagged myapp:latest"
	buildKitLegacySuccess = regexp.MustCompile(`^(Successfully\s+(?:built|tagged))\s+(.+?)(?:\r?\n)?$`)

	// Matches valid Dockerfile instructions (case-insensitive) to prevent false positives
	// when parsing legacy "Step X/Y :" lines from unrelated tools.
	buildKitInstruction = regexp.MustCompile(`(?i)^(?:RUN|COPY|ADD|FROM|WORKDIR|ENV|ARG|CMD|ENTRYPOINT|USER|EXPOSE|LABEL|HEALTHCHECK|SHELL|VOLUME|ONBUILD|STOPSIGNAL|MAINTAINER)\b`)

	// Extracts step progress fractions like "2/5" inside bracketed stage descriptors.
	buildKitFraction = regexp.MustCompile(`(?:^|\s)(\d+)/(\d+)(?:\]|\s|$)`)

	// --- Docker Compose multiplexed log patterns ---

	// Matches Docker Compose v1 (`web_1 | msg`) and v2 (`project-web-1  | msg` or `web-1 │ msg`)
	// multiplexed container output. Requiring the replica suffix (`-\d+` or `_\d+`) avoids
	// false positives on arbitrary shell pipelines.
	dockerComposeLine = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9_.-]*[-_]\d+)\s+[|│]\s?(.*?)(?:\r?\n)?$`)

	// Matches Docker Compose v2 lifecycle status lines:
	// e.g. " ✔ Container myapp-db-1  Healthy", " ⠿ Network myapp_default  Creating"
	dockerComposeLifecycle = regexp.MustCompile(`^\s*([✔⠿⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏+-])\s+(Container|Network|Volume)\s+(\S+)\s+(\S+)(?:\r?\n)?$`)

	// Matches container exit notices emitted during `docker compose up`:
	// e.g. "myapp-worker-1 exited with code 0" or "web-1 exited with code 137"
	dockerComposeExit = regexp.MustCompile(`^([a-zA-Z0-9][a-zA-Z0-9_.-]*[-_]\d+)\s+exited with code\s+(\d+)(?:\r?\n)?$`)
)

// Curated high-contrast ANSI 256 colors for distinguishing Docker Compose services.
// Using a package-level slice avoids allocating a new slice on every log line.
var composePalette = []lipgloss.Color{
	lipgloss.Color("39"),  // Deep sky blue
	lipgloss.Color("42"),  // Spring green
	lipgloss.Color("214"), // Warm amber
	lipgloss.Color("141"), // Soft violet
	lipgloss.Color("45"),  // Bright cyan
	lipgloss.Color("204"), // Coral pink
	lipgloss.Color("114"), // Sage green
	lipgloss.Color("220"), // Gold
}

// Pre-allocated lipgloss styles for consistent, zero-allocation rendering.
var (
	dockerFinalErrorStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("9")) // Bright red

	dockerChildLabelStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("63")) // Royal blue/purple

	dockerTreeBranchStyle = lipgloss.NewStyle().
				Faint(true)

	dockerStatusStepStyle = lipgloss.NewStyle().
				Faint(true)

	dockerSuccessBadgeStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("10")) // Bright green

	composePipeStyle = lipgloss.NewStyle().
				Faint(true)

	composeExitOKStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("10")) // Bright green

	composeExitErrStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("9")) // Bright red
)

// dockerBuildSteps is a stateful parser/formatter (Imperative Shell state tracker)
// that normalizes BuildKit task IDs, legacy builder outputs, and Docker Compose
// multiplexed container streams into structured terminal output.
type dockerBuildSteps struct {
	numbers        map[string]int
	children       map[string]int
	totals         map[string]string
	composeStyles  map[string]lipgloss.Style
	composeMaxName int
	lastKey        string
	next           int
	separator      string
	colors         DockerColors
	opts           Options
	stepTools      map[string]Tool
	activeTools    map[string]Tool
	pnpmSessions   map[string]*pnpmSession
}

// newDockerBuildSteps initializes internal maps so writes never panic on a nil map.
// In Go, reading from a nil map is safe, but writing to a nil map causes a runtime panic.
func newDockerBuildSteps() *dockerBuildSteps {
	return &dockerBuildSteps{
		numbers:       make(map[string]int),
		children:      make(map[string]int),
		totals:        make(map[string]string),
		composeStyles: make(map[string]lipgloss.Style),
		separator:     "",
		colors:        DefaultDockerColors(),
		stepTools:     make(map[string]Tool),
		activeTools:   make(map[string]Tool),
		pnpmSessions:  make(map[string]*pnpmSession),
	}
}

func (s *dockerBuildSteps) flushPending() string {
	if s == nil || len(s.pnpmSessions) == 0 {
		return ""
	}

	var out strings.Builder
	// Preserve the visible Docker step order even when BuildKit interleaves IDs.
	for number := 1; number <= s.next; number++ {
		for key, stepNumber := range s.numbers {
			if stepNumber != number {
				continue
			}
			if session := s.pnpmSessions[key]; session != nil {
				out.WriteString(session.flushPending(s.opts))
				delete(s.pnpmSessions, key)
			}
			break
		}
	}
	return out.String()
}

func (s *dockerBuildSteps) format(text string) (string, bool) {
	// BuildKit reuses step IDs across independent builds.
	if strings.HasPrefix(text, "#0 building with ") {
		clear(s.numbers)
		clear(s.children)
		clear(s.totals)
		clear(s.stepTools)
		clear(s.activeTools)
		clear(s.pnpmSessions)
		s.next = 0
		s.lastKey = ""
		return text, true
	}

	if m := buildKitFinalError.FindStringSubmatch(text); m != nil {
		badge := dockerFinalErrorStyle.Render("✖ STEP " + m[1] + " ERROR")
		return badge + "  " + m[2] + "\n", true
	}

	if m := buildKitSolveError.FindStringSubmatch(text); m != nil {
		badge := dockerFinalErrorStyle.Render("✖ BUILD ERROR")
		return badge + "  " + m[1] + "\n", true
	}

	if m := buildKitStatus.FindStringSubmatch(text); m != nil {
		if number, ok := s.numbers[m[1]]; ok {
			icons := resolveDiagnosticIcons(s.opts.DiagnosticIcons, !s.opts.ASCIISymbols)
			symbol := icons.Success
			if m[2] == "ERROR" { symbol = icons.Error }
			if m[2] == "CACHED" { symbol = icons.Info }
			statusText := s.renderStatus(m[2])
			stepLabel := wrapANSI("2", fmt.Sprintf("STEP %d", number))
			duration := renderDurationSuffix(m[3], s.opts)
			prefix := ""
			if session := s.pnpmSessions[m[1]]; session != nil {
				prefix = session.flushPending(s.opts)
				delete(s.pnpmSessions, m[1])
			}
			branch := "╰─"
			if s.opts.ASCIISymbols {
				branch = "\\-"
			}
			return prefix + fmt.Sprintf(
				"%s %s %s  %s%s\n",
				wrapANSI("2", branch),
				wrapANSI(s.statusColor(m[2]), symbol),
				stepLabel,
				statusText,
				duration,
			), true
		}
	}

	if out, ok := s.tryFormatHeader(text); ok {
		return out, true
	}

	if m := buildKitLegacySuccess.FindStringSubmatch(text); m != nil {
		badge := dockerSuccessBadgeStyle.Render("✔ " + m[1])
		return fmt.Sprintf("%s  %s\n", badge, highlightLine(m[2])), true
	}

	if m := buildKitLegacyChild.FindStringSubmatch(text); m != nil && s.lastKey != "" {
		return s.formatChildLine(s.lastKey, "", m[1]), true
	}

	if m := buildKitChild.FindStringSubmatch(text); m != nil {
		if _, ok := s.numbers[m[1]]; ok {
			return s.formatChildLine(m[1], m[2], m[3]), true
		}
	}

	if m := dockerComposeLine.FindStringSubmatch(text); m != nil {
		return s.formatComposeLine(m[1], m[2]), true
	}

	if m := dockerComposeExit.FindStringSubmatch(text); m != nil {
		return s.formatComposeExit(m[1], m[2]), true
	}

	if m := dockerComposeLifecycle.FindStringSubmatch(text); m != nil {
		return s.formatComposeLifecycle(m[1], m[2], m[3], m[4]), true
	}

	return "", false
}

func (s *dockerBuildSteps) tryFormatHeader(text string) (string, bool) {
	var key, command, stage, total string

	if m := buildKitHeader.FindStringSubmatch(text); m != nil {
		key, command = m[1], m[3]
		stage, total = parseBuildKitBracket(m[2])
	} else if m := buildKitLegacyHeader.FindStringSubmatch(text); m != nil && buildKitInstruction.MatchString(m[3]) {
		key, command, total = "legacy-"+m[1], m[3], m[2]
	}

	if key == "" {
		return "", false
	}

	if _, exists := s.numbers[key]; exists {
		// Preserve repeated headers without emitting another card.
		return text, true
	}

	needsSpacing := s.next > 0
	s.next++
	s.numbers[key] = s.next
	s.lastKey = key
	if tool := detectDockerRunTool(command); tool != Generic {
		s.stepTools[key] = tool
		s.activeTools[key] = tool
		if tool == PNPM {
			s.pnpmSessions[key] = newPNPMSession(command)
		}
	}
	if total != "" {
		s.totals[key] = total
	}

	var out strings.Builder
	if needsSpacing {
		if s.separator != "" {
			out.WriteString(renderSGR(s.separator, "2", responsiveDividerColor(s.opts)))
			out.WriteByte('\n')
		} else {
			out.WriteByte('\n')
		}
	}

	node := "●"
	rail := "│"
	toolNode := "◆"
	if s.opts.ASCIISymbols {
		node = "o"
		rail = "|"
		toolNode = "*"
	}

	fmt.Fprintf(
		&out,
		"%s %s",
		wrapANSI("1;"+stepAccentForeground(s.opts), node),
		renderParentStepLabel(s.next, stage, s.opts),
	)
	if tool := s.stepTools[key]; tool != Generic {
		fmt.Fprintf(
			&out,
			"  %s %s",
			wrapANSI(semanticColor(s.opts.SemanticColors.Info, "36"), toolNode),
			wrapANSI(semanticColor(s.opts.SemanticColors.Info, "36"), toolName(tool)),
		)
	}
	out.WriteByte('\n')
	out.WriteString(wrapANSI("2", rail))
	out.WriteByte('\n')

	out.WriteString(renderDockerInstruction(command, s.opts))
	return out.String(), true
}

func (s *dockerBuildSteps) formatChildLine(key, elapsed, rawBody string) string {
	number := s.numbers[key]
	body := strings.TrimSpace(rawBody)

	baseTool := s.stepTools[key]
	if baseTool == "" {
		baseTool = Generic
	}
	tool := s.activeTools[key]
	if tool == "" {
		tool = Generic
	}
	detected := detectNestedDockerTool(body)
	if detected != Generic && detected != Docker {
		tool = detected
		s.activeTools[key] = detected
	}
	if tool == Generic {
		tool = baseTool
	}

	// pnpm progress is a state stream, not a sequence of independent log rows.
	// Collapse snapshots and lifecycle chatter into one package/session card.
	if baseTool == PNPM {
		session := s.pnpmSessions[key]
		if session == nil {
			session = newPNPMSession("")
			s.pnpmSessions[key] = session
		}
		if detected == PNPM || detected == Generic || tool == PNPM {
			if rendered, handled := session.consume(body, s.opts); handled {
				return rendered
			}
		}
	}

	s.children[key]++
	child := s.children[key]

	if diag := parseNestedDockerDiagnostic(tool, body); diag != nil && s.opts.Mode == Transform {
		return renderDockerNestedDiagnostic(number, child, elapsed, tool, baseTool, diag, s.opts)
	}

	rendered := renderDockerNestedBody(tool, body, s.opts)
	return renderDockerNestedStep(number, child, elapsed, tool, baseTool, rendered, s.opts)
}

func renderDockerNestedStep(number, child int, elapsed string, tool, baseTool Tool, rendered string, opts Options) string {
	styled := strings.TrimSpace(rendered)
	if styled == "" {
		return ""
	}
	if !ansiPattern.MatchString(styled) {
		styled = highlightLineWithColors(styled, opts.SemanticColors)
	}

	branch := "├─"
	if opts.ASCIISymbols {
		branch = "+-"
	}
	prefix := wrapANSI("2", branch) + " " + renderChildStepBadge(number, child, opts)
	if elapsed != "" {
		prefix += " " + renderDuration(elapsed+"s", opts)
	}
	if tool != Generic && tool != baseTool {
		prefix += "  " + wrapANSI(semanticColor(opts.SemanticColors.Info, "36"), "◆ "+toolName(tool))
	}

	// ANSI-aware wrapping preserves SGR colors and OSC8 hyperlinks emitted by
	// nested tool renderers. Never strip/re-highlight here: Docker owns only
	// hierarchy and indentation, while pnpm/TypeScript own their semantics.
	wrapped := ansi.Wrap(styled, 54, "/:@")
	lines := strings.Split(wrapped, "\n")

	var out strings.Builder
	for i, line := range lines {
		if i == 0 {
			out.WriteString(prefix)
			out.WriteString("  ")
		} else {
			cont := "│    "
			if opts.ASCIISymbols {
				cont = "|    "
			}
			out.WriteString(wrapANSI("2", cont))
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	return out.String()
}

func parseNestedDockerDiagnostic(tool Tool, body string) *Diagnostic {
	clean := strings.TrimSpace(ansiPattern.ReplaceAllString(body, ""))
	if strings.HasPrefix(clean, "{") {
		var structured Diagnostic
		if err := json.Unmarshal([]byte(clean), &structured); err == nil && structured.Message != "" && structured.Tool != "" {
			if structured.Tool == Auto || structured.Tool == Generic {
				structured.Tool = tool
			}
			return &structured
		}
	}
	return ParseDiagnostic(tool, body)
}

func renderDockerNestedDiagnostic(number, child int, elapsed string, tool, baseTool Tool, d *Diagnostic, opts Options) string {
	nestedOpts := opts
	if nestedOpts.Detail == "" {
		nestedOpts.Detail = DetailCompact
	}

	// Render the nested diagnostic through exactly the same canonical component
	// used outside Docker. Docker owns only the timeline metadata above it.
	// Do not indent, wrap, strip, or recolor the rendered diagnostic: doing so
	// changes separators, source gutters, ANSI syntax colors, OSC8 links, and
	// quick-fix previews.
	rendered := strings.TrimRight(string(renderLinkedDiagnostic(d, nestedOpts)), "\r\n")
	if rendered == "" {
		return ""
	}

	branch := "├─"
	if opts.ASCIISymbols {
		branch = "+-"
	}

	var meta strings.Builder
	fmt.Fprintf(&meta, "%s %s", wrapANSI("2", branch), renderChildStepBadge(number, child, opts))
	if elapsed != "" {
		fmt.Fprintf(&meta, " %s", renderDuration(elapsed+"s", opts))
	}
	if tool != Generic && tool != baseTool {
		fmt.Fprintf(&meta, "  %s", wrapANSI(semanticColor(opts.SemanticColors.Info, "36"), "◆ "+toolName(tool)))
	}
	meta.WriteByte('\n')

	return meta.String() + rendered + "\n"
}


func toolName(tool Tool) string {
	switch tool {
	case TypeScript:
		return "tsc"
	case GoCompiler:
		return "go"
	default:
		return string(tool)
	}
}

func renderDockerInstruction(command string, opts Options) string {
	command = strings.TrimSpace(ansiPattern.ReplaceAllString(command, ""))
	if command == "" {
		return ""
	}

	if len(command) >= 3 && strings.EqualFold(command[:3], "RUN") &&
		(len(command) == 3 || command[3] == ' ' || command[3] == '\t') {
		source := strings.TrimSpace(command[3:])
		info := semanticColor(opts.SemanticColors.Info, "36")
		label := " RUN "
		if opts.ASCIISymbols {
			label = "[RUN]"
		}
		badge := wrapANSI("1;7;"+info, label)

		branch := "├─"
		play := "▶"
		rail := "│"
		childBranch := "├─"
		lastBranch := "╰─"
		prompt := "$"
		if opts.ASCIISymbols {
			branch = "+-"
			play = ">"
			rail = "|"
			childBranch = "+-"
			lastBranch = "\\-"
		}

		var out strings.Builder
		out.WriteString(wrapANSI("2", branch))
		out.WriteByte(' ')
		out.WriteString(wrapANSI(info, play))
		out.WriteByte(' ')
		out.WriteString(badge)
		out.WriteByte('\n')

		plan, err := shellExecutionPlan(source)
		if err != nil || len(plan) == 0 {
			plan = []shellExecutionNode{{Source: source}}
		}

		width := 48
		if opts.ViewportWidth > 0 {
			width = opts.ViewportWidth - 12
			if width < 24 {
				width = 24
			}
			if width > 68 {
				width = 68
			}
		}

		for index, node := range plan {
			nodeBranch := childBranch
			if index == len(plan)-1 {
				nodeBranch = lastBranch
			}

			highlighted := highlightShellCommandAST(node.Source, opts)
			lines := wrapShellANSIWords(highlighted, width)
			if len(lines) == 0 {
				continue
			}

			marker := prompt
			if node.Connector != "" {
				marker = node.Connector
			}
			styledMarker := wrapANSI("2", marker)
			if node.Connector != "" {
				styledMarker = styleShellSemantic(node.Connector, shellSemanticOperator, opts)
			}

			prefix := rail + "  " + nodeBranch + " "
			out.WriteString(wrapANSI("2", prefix))
			out.WriteString(renderCommandSurface(styledMarker+" "+lines[0], opts))
			out.WriteByte('\n')

			// Wrapped arguments belong to the same AST node. They intentionally
			// receive no branch/arrow of their own: indentation communicates a
			// visual continuation without pretending a flag is another command.
			continuationPrefix := rail + "     " + strings.Repeat(" ", len([]rune(marker))+1)
			for _, line := range lines[1:] {
				out.WriteString(wrapANSI("2", continuationPrefix))
				out.WriteString(renderCommandSurface(line, opts))
				out.WriteByte('\n')
			}
		}
		return out.String()
	}

	var out strings.Builder
	for i, line := range wrapDockerPlain(command, 54) {
		prefix := "├─ "
		if opts.ASCIISymbols {
			prefix = "+- "
		}
		if i > 0 {
			prefix = "   "
		}
		colored := line
		if highlighted, err := SyntaxHighlightWithTheme(line, "dockerfile", opts.SyntaxTheme); err == nil {
			colored = strings.TrimRight(highlighted, "\r\n")
		}
		out.WriteString(prefix)
		out.WriteString(renderCommandSurface(colored, opts))
		out.WriteByte('\n')
	}
	return out.String()
}

func wrapShellANSIWords(text string, width int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if width < 16 {
		width = 16
	}

	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	lines := make([]string, 0, 2)
	var current strings.Builder
	currentWidth := 0

	flush := func() {
		if current.Len() == 0 {
			return
		}
		lines = append(lines, current.String())
		current.Reset()
		currentWidth = 0
	}

	for _, word := range words {
		wordWidth := ansi.StringWidth(word)
		if current.Len() == 0 {
			current.WriteString(word)
			currentWidth = wordWidth
			continue
		}
		if currentWidth+1+wordWidth > width {
			flush()
			current.WriteString(word)
			currentWidth = wordWidth
			continue
		}
		current.WriteByte(' ')
		current.WriteString(word)
		currentWidth += 1 + wordWidth
	}
	flush()
	return lines
}

func wrapDockerPlain(text string, width int) []string {
	text = strings.TrimSpace(ansiPattern.ReplaceAllString(text, ""))
	if text == "" {
		return nil
	}
	if width < 16 {
		width = 16
	}
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			continue
		}
		var current strings.Builder
		for _, word := range words {
			if current.Len() == 0 {
				current.WriteString(word)
				continue
			}
			if current.Len()+1+len(word) > width {
				lines = append(lines, current.String())
				current.Reset()
				current.WriteString(word)
				continue
			}
			current.WriteByte(' ')
			current.WriteString(word)
		}
		if current.Len() > 0 {
			lines = append(lines, current.String())
		}
	}
	return lines
}


func detectDockerRunTool(command string) Tool {
	command = strings.TrimSpace(command)
	if len(command) < 4 || !strings.EqualFold(command[:3], "RUN") || (len(command) > 3 && command[3] != ' ' && command[3] != '\t') {
		return Generic
	}
	source := strings.TrimSpace(command[3:])
	if analysis, err := AnalyzeShell(source, "sh"); err == nil {
		for _, cmd := range analysis.Commands {
			if cmd.Tool != Generic && cmd.Tool != Docker {
				return cmd.Tool
			}
		}
	}
	return Generic
}

func detectNestedDockerTool(body string) Tool {
	clean := strings.TrimSpace(ansiPattern.ReplaceAllString(body, ""))
	if strings.HasPrefix(clean, "{") {
		var structured Diagnostic
		if err := json.Unmarshal([]byte(clean), &structured); err == nil && structured.Tool != "" && structured.Tool != Auto && structured.Tool != Generic {
			return structured.Tool
		}
	}
	if strings.HasPrefix(clean, "> ") {
		command := strings.TrimSpace(strings.TrimPrefix(clean, "> "))
		if analysis, err := AnalyzeShell(command, "sh"); err == nil {
			for _, cmd := range analysis.Commands {
				if cmd.Tool != Generic && cmd.Tool != Docker {
					return cmd.Tool
				}
			}
		}
	}
	if isPNPMOutput(clean) {
		return PNPM
	}
	if detected := Detect(clean); detected != Docker {
		return detected
	}
	return Generic
}

func renderDockerNestedBody(tool Tool, body string, opts Options) string {
	clean := strings.TrimSpace(ansiPattern.ReplaceAllString(body, ""))
	if strings.HasPrefix(clean, "> ") {
		command := strings.TrimSpace(strings.TrimPrefix(clean, "> "))
		prompt := "›"
		if opts.ASCIISymbols {
			prompt = ">"
		}
		highlighted := highlightShellCommandAST(command, opts)
		return wrapANSI("2", prompt) + " " + renderCommandSurface(highlighted, opts)
	}
	if tool == Generic {
		return strings.TrimRight(highlightLine(body), "\r\n")
	}
	if tool == PNPM {
		if colored, ok := highlightPNPMMode(body, opts, false); ok {
			return strings.TrimRight(colored, "\r\n")
		}
	}
	if diag := parseNestedDockerDiagnostic(tool, body); diag != nil && opts.Mode == Transform {
		return strings.TrimRight(string(renderLinkedDiagnostic(diag, opts)), "\r\n")
	}
	event := Event{Tool: tool, Level: Classify(body), Text: body + "\n"}
	return strings.TrimRight(string(Render(event, opts)), "\r\n")
}

func (s *dockerBuildSteps) formatComposeLine(service, payload string) string {
	style := s.composeStyleFor(service)
	padded := s.padComposeService(service)
	pipe := composePipeStyle.Render("│")

	return fmt.Sprintf("%s %s %s\n", style.Render(padded), pipe, highlightLine(payload))
}

func (s *dockerBuildSteps) formatComposeExit(service, code string) string {
	style := s.composeStyleFor(service)
	status := composeExitOKStyle.Render("exited with code " + code)
	if code != "0" {
		status = composeExitErrStyle.Render("exited with code " + code)
	}
	return fmt.Sprintf("  ● %s %s\n", style.Render(service), status)
}

func (s *dockerBuildSteps) formatComposeLifecycle(symbol, kind, name, state string) string {
	style := s.composeStyleFor(name)
	stateStyle := dockerStatusStepStyle
	switch strings.ToLower(state) {
	case "healthy", "started", "running", "created":
		stateStyle = dockerSuccessBadgeStyle
	case "error", "unhealthy", "exited":
		stateStyle = dockerFinalErrorStyle
	}

	return fmt.Sprintf("  %s %s %s  %s\n",
		stateStyle.Render(symbol),
		dockerStatusStepStyle.Render(kind),
		style.Render(name),
		stateStyle.Render(state),
	)
}

func (s *dockerBuildSteps) composeStyleFor(service string) lipgloss.Style {
	if style, ok := s.composeStyles[service]; ok {
		return style
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(service))
	color := composePalette[int(h.Sum32())%len(composePalette)]

	style := lipgloss.NewStyle().Bold(true).Foreground(color)
	s.composeStyles[service] = style
	return style
}

func (s *dockerBuildSteps) padComposeService(service string) string {
	n := len(service)
	if n > composeMaxServiceWidth {
		return service[:composeMaxServiceWidth-1] + "…"
	}
	if n > s.composeMaxName {
		s.composeMaxName = n
	}
	return service + strings.Repeat(" ", s.composeMaxName-n)
}

func (s *dockerBuildSteps) statusColor(status string) string {
	switch status {
	case "ERROR":
		return s.colors.Error
	case "CACHED":
		return s.colors.Cached
	default:
		return s.colors.Done
	}
}

func (s *dockerBuildSteps) renderStatus(status string) string {
	color := s.colors.Done
	switch status {
	case "CACHED":
		color = s.colors.Cached
	case "ERROR":
		color = s.colors.Error
	}
	return renderSGR(status, color)
}

func parseBuildKitBracket(meta string) (stage, total string) {
	if fraction := buildKitFraction.FindStringSubmatch(meta); fraction != nil {
		total = fraction[2]
		prefix := strings.TrimSpace(strings.TrimSuffix(meta, strings.TrimSpace(fraction[0])))
		if prefix != "" {
			parts := strings.Fields(prefix)
			stage = parts[len(parts)-1]
		}
	}
	return stage, total
}

func renderSGR(text string, codes ...string) string {
	var valid []string
	for _, code := range codes {
		if c := strings.TrimSpace(code); c != "" {
			valid = append(valid, c)
		}
	}
	if len(valid) == 0 {
		return text
	}

	return "\x1b[" + strings.Join(valid, "m\x1b[") + "m" + text + "\x1b[0m"
}
