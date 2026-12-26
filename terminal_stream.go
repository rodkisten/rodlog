package rodlog

import (
	"bytes"
	"encoding/json"
	"github.com/rodkisten/rodlog/internal/recall"
	"github.com/rodkisten/rodlog/ui"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/mattn/go-runewidth"
)

// TerminalStream adds only SGR color to complete, plain terminal lines.
// Incomplete lines, control sequences and alternate screens remain lossless.
// It never delays a prompt while waiting for a newline.
type TerminalStream struct {
	recallExitCode  int
	recallExitKnown bool

	// Recall is optional and session-local.
	// A nil value preserves the original transport.
	Recall *recall.Session

	ProjectConfig    ProjectConfig
	Projects         map[string]ProjectOverride
	ProjectDirectory string
	stepProject      ProjectContext
	stepWorkspace    WorkspaceContext
	Colors           SemanticColors
	// Marker enables the session-scoped, invisible Zsh command protocol.
	Marker                  string
	Width                   func() int
	GitRemote               string
	NoCommitLinks           bool
	commitBase              string
	commitRemoteSeen        bool
	NoColor                 bool
	NoPill                  bool
	active, enhanced        bool
	gitSummary              gitTerminalSummary
	sectionTool             Tool
	sectionOrigin           ui.Origin
	inGitDiff               bool
	activityUnsafe          bool
	stepLabel               string
	stepStarted             time.Time
	stepSourceDuration      time.Duration
	stepSourceDurationKnown bool
	stepExitCode            int
	stepExitKnown           bool
	gitDiffFile             string
	sectionTests            bool
	tokenWarnings           int
	semanticPending         []byte
	managedAssembly         bool
	pending                 []byte
	partial, alternate      bool
	styles                  uint32
	promptTail              [4]byte
	state                   byte
	sequence                []byte
}

// TransformChunk preserves read boundaries when partial output must be forwarded.
func (s *TerminalStream) renderOutput(chunk []byte) []byte {

	if s.Recall != nil && s.active {
		s.Recall.Observe(chunk)
	}

	var out bytes.Buffer
	for len(chunk) > 0 {
		n := bytes.IndexByte(chunk, '\n')
		complete := n >= 0
		if complete {
			n++
		} else {
			n = len(chunk)
		}
		if complete && !s.NoColor && (s.Marker == "" || s.active) && !s.partial && !s.alternate && s.styles == 0 && s.state == 0 && !s.inGitDiff && terminalJSONMode() != "raw" {
			if size := terminalJSONChunk(chunk); size > n {
				n = size
			}
		}
		part := chunk[:n]
		if s.active && !s.NoColor && !s.NoPill && !s.alternate && s.state == 0 && s.styles == 0 {
			s.gitSummary.observe(part)
		} else if s.active {
			s.gitSummary.line = s.gitSummary.line[:0]
			s.gitSummary.opaque = true
		}
		safe := !s.NoColor && (s.Marker == "" || s.active) && complete && !s.partial && !s.alternate && s.styles == 0 && s.state == 0
		for i, b := range part {
			if b == '\r' && i+1 < len(part) && part[i+1] == '\n' && s.state == 0 {
				continue
			}
			if !s.scan(b) {
				safe = false
			}
		}
		if s.active {
			// Interactive control output may reposition the cursor or hide input.
			// Suspend transient drawing until the next command boundary.
			if !safe || !plainTerminalText(part) {
				s.activityUnsafe = true
			}
		}
		if safe && len(part) <= 8192 && plainTerminalText(part) {
			if label := terminalStepLabel(string(part)); label != "" {
				if s.stepLabel != "" {
					result := s.finishSemanticStep()

					if result != "" {
						out.WriteString(result)

						if strings.HasSuffix(result, "\r\n") {
							out.WriteString("\r\n")
						} else {
							out.WriteString("\n")
						}
					}
				}
				s.stepExitKnown = false
				s.stepLabel = label
				s.stepWorkspace = s.resolveStepWorkspace()
				s.stepProject = s.stepWorkspace.Project
				s.stepStarted = time.Now()
				s.stepSourceDuration = 0
				s.stepSourceDurationKnown = false
			}

			if duration, ok := parseSourceDuration(string(part)); ok {
				if s.stepLabel != "" {
					s.stepSourceDuration = duration
					s.stepSourceDurationKnown = true
				}
				s.partial = !complete
				chunk = chunk[n:]
				continue
			}
			if s.stepLabel != "" {
				if code, ok := semanticStepExit(string(part)); ok {
					s.stepExitCode = code
					s.stepExitKnown = true
				}
			}

			var colored string
			if bytes.Count(part, []byte("\n")) > 1 {
				colored, _ = terminalJSON(string(part), Options{Color: true, SemanticColors: s.Colors, ViewportWidth: s.commandWidth()}, terminalJSONMode())
			} else {
				var linked bool
				colored, linked = s.linkGitCommits(string(part))
				if !linked {
					colored = s.composeTerminalLine(string(part))
				}
			}
			if colored != string(part) && s.active {
				s.enhanced = true
			}
			if strings.HasSuffix(string(part), "\r\n") {
				colored = strings.ReplaceAll(strings.ReplaceAll(colored, "\r\n", "\n"), "\n", "\r\n")
			}
			if s.stepProject.Name != "" &&
				terminalStepLabel(string(part)) != "" {
				if heading := s.contextualStepHeading(string(part)); heading != "" {
					colored = heading
				}
			}

			out.WriteString(colored)
		} else {
			s.tokenWarnings = 0
			s.sectionTool, s.sectionTests = Tool(""), false
			out.Write(part)
		}
		if len(part) >= len(s.promptTail) {
			copy(s.promptTail[:], part[len(part)-len(s.promptTail):])
		} else {
			copy(s.promptTail[:], s.promptTail[len(part):])
			copy(s.promptTail[len(s.promptTail)-len(part):], part)
		}
		s.partial = !complete
		chunk = chunk[n:]
	}
	return out.Bytes()
}

func plainTerminalText(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for _, r := range string(data) {
		if unicode.IsControl(r) && r != '\t' && r != '\r' && r != '\n' {
			return false
		}
	}
	return true
}

// scan tracks terminal strings and CSI sequences across arbitrary read splits.
// Even malformed or unfamiliar control sequences are forwarded unchanged.
func (s *TerminalStream) scan(b byte) bool {
	switch s.state {
	case 1: // ESC
		switch b {
		case '[':
			s.state = 2
			s.sequence = s.sequence[:0]
		case ']', 'P', 'X', '^', '_':
			s.state = 3
		case 0x1b:
		default:
			s.state = 0
		}
	case 2: // CSI
		if b >= 0x40 && b <= 0x7e {
			s.finishCSI(b)
			s.state = 0
		} else if b == 0x1b {
			s.state = 1
		} else if len(s.sequence) < 128 {
			s.sequence = append(s.sequence, b)
		}
	case 3: // OSC/DCS/SOS/PM/APC
		if b == 7 {
			s.state = 0
		} else if b == 0x1b {
			s.state = 4
		}
	case 4: // possible ST
		if b == '\\' || b == 7 {
			s.state = 0
		} else if b != 0x1b {
			s.state = 3
		}
	default:
		if b == 0x1b {
			s.state = 1
			return false
		}
		// Byte-level controls, including interior carriage returns, are raw.
		return b >= 0x20 && b != 0x7f || b == '\t' || b == '\n'
	}
	return false
}

func (s *TerminalStream) finishCSI(final byte) {
	params := string(s.sequence)
	if final == 'm' {
		s.updateSGR(params)
	}
	if (final == 'h' || final == 'l') && strings.HasPrefix(params, "?") {
		for _, mode := range strings.Split(params[1:], ";") {
			if mode == "47" || mode == "1047" || mode == "1049" {
				s.alternate = final == 'h'

				if s.alternate && s.Recall != nil {
					s.Recall.Exclude()
				}

			}
		}
	}
}

// Track attributes individually so prompt resets do not suppress later output.
const (
	styleIntensity uint32 = 1 << iota
	styleItalic
	styleUnderline
	styleBlink
	styleInverse
	styleConceal
	styleStrike
	styleForeground
	styleBackground
	styleFrame
	styleOverline
	styleUnderlineColor
	styleUnknown
)

func (s *TerminalStream) updateSGR(params string) {
	fields := strings.Split(params, ";")
	for i := 0; i < len(fields); i++ {
		switch fields[i] {
		case "", "0":
			s.styles = 0
		case "1", "2":
			s.styles |= styleIntensity
		case "22":
			s.styles &^= styleIntensity
		case "3", "20":
			s.styles |= styleItalic
		case "23":
			s.styles &^= styleItalic
		case "4", "21":
			s.styles |= styleUnderline
		case "24":
			s.styles &^= styleUnderline
		case "5", "6":
			s.styles |= styleBlink
		case "25":
			s.styles &^= styleBlink
		case "7":
			s.styles |= styleInverse
		case "27":
			s.styles &^= styleInverse
		case "8":
			s.styles |= styleConceal
		case "28":
			s.styles &^= styleConceal
		case "9":
			s.styles |= styleStrike
		case "29":
			s.styles &^= styleStrike
		case "30", "31", "32", "33", "34", "35", "36", "37", "90", "91", "92", "93", "94", "95", "96", "97":
			s.styles |= styleForeground
		case "40", "41", "42", "43", "44", "45", "46", "47", "100", "101", "102", "103", "104", "105", "106", "107":
			s.styles |= styleBackground
		case "39":
			s.styles &^= styleForeground
		case "49":
			s.styles &^= styleBackground
		case "51", "52":
			s.styles |= styleFrame
		case "54":
			s.styles &^= styleFrame
		case "53":
			s.styles |= styleOverline
		case "55":
			s.styles &^= styleOverline
		case "59":
			s.styles &^= styleUnderlineColor
		case "38", "48", "58":
			switch fields[i] {
			case "38":
				s.styles |= styleForeground
			case "48":
				s.styles |= styleBackground
			case "58":
				s.styles |= styleUnderlineColor
			}
			// Color components, including zeros, are not reset commands.
			if i+1 < len(fields) && fields[i+1] == "5" && i+2 < len(fields) {
				i += 2
			} else if i+1 < len(fields) && fields[i+1] == "2" && i+4 < len(fields) {
				i += 4
			} else {
				s.styles |= styleUnknown
				return
			}
		default:
			s.styles |= styleUnknown
		}
	}
}

// Copy forwards all bytes immediately, even if the upstream command never
// terminates its current line. No raw output is stored or persisted.
func (s *TerminalStream) Copy(
	dst io.Writer, src io.Reader,
) error {
	if s.Marker == "" || s.NoColor {
		return s.copyRaw(dst, src)
	}
	return s.copyManaged(dst, src, false)
}

func (s *TerminalStream) copyRaw(
	dst io.Writer, src io.Reader,
) error {
	buffer := make([]byte, 32*1024)
	for {
		n, err := src.Read(buffer)
		if n > 0 {
			data := s.TransformChunk(buffer[:n])
			written, writeErr := dst.Write(data)
			if writeErr != nil {
				return writeErr
			}
			if written != len(data) {
				return io.ErrShortWrite
			}
		}
		if err != nil {
			data := s.flushSemanticPending()
			if len(data) > 0 {
				n, writeErr := dst.Write(data)
				if writeErr != nil {
					return writeErr
				}
				if n != len(data) {
					return io.ErrShortWrite
				}
			}
		}
		if err == io.EOF {
			if len(s.pending) > 0 {
				_, err := dst.Write(s.pending)
				s.pending = nil
				return err
			}
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// terminalSection decorates explicit pipeline headings without buffering prompts.
func terminalSection(line string, width int) (string, bool) {
	return terminalSectionWithPalette(line, width, ui.DefaultOriginPalette())
}

func terminalSectionWithPalette(line string, width int, palette ui.OriginPalette) (string, bool) {
	return terminalSectionContext(line, width, palette, "")
}

func terminalSectionContext(line string, width int, palette ui.OriginPalette, context ui.Origin) (string, bool) {
	clean := strings.TrimSpace(line)
	var delimiter string
	for _, candidate := range []string{"===", "━━━", "---", "───", "———"} {
		if strings.HasPrefix(clean, candidate+" ") && strings.HasSuffix(clean, " "+candidate) {
			delimiter = candidate
			break
		}
	}
	if delimiter == "" || width < 12 || width > 1000 {
		return line, false
	}
	label := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(clean, delimiter), delimiter))
	if label == "" || strings.ContainsRune(label, '\t') {
		return line, false
	}
	origin := terminalContextOrigin(label, context)
	tool := string(origin)
	if !explicitStepTool(label, tool) && (context == "" || context != origin) {
		tool = "STEP"
	}
	color := terminalOriginRGB(origin, palette)
	head := " " + tool + " "
	tail := " " + label + " "
	used := runewidth.StringWidth(head) + 1 + runewidth.StringWidth(tail)
	width -= 3
	if used > width {
		return line, false
	}
	ending := "\n"
	if strings.HasSuffix(line, "\r\n") {
		ending = "\r\n"
	}
	if tool == "STEP" {
		if used+2 > width {
			return line, false
		}
		return "\x1b[0;38;2;98;102;110m" +
			"\x1b[1;38;2;255;255;255;48;2;98;102;110m" + head +
			"\x1b[0;38;2;98;102;110;48;2;53;56;62m" +
			"\x1b[38;2;255;255;255m" + tail + strings.Repeat(" ", width-used-2) +
			"\x1b[0;38;2;53;56;62m\x1b[0m" + ending, true
	}
	return "\x1b[1;38;2;16;22;34;48;2;" + color + "m" + head +
		"\x1b[0;38;2;" + color + ";48;2;35;48;65m" + tail + strings.Repeat(" ", width-used) + "\x1b[0m" + ending, true
}

// terminalStructuredEvent accepts only the known event schema. Unknown fields
// or unsafe values fall back to the original JSON rather than losing data.
func terminalStructuredEvent(line string, opts Options) (string, bool) {
	var fields map[string]json.RawMessage
	if json.Unmarshal([]byte(line), &fields) != nil || len(fields) < 3 {
		return line, false
	}
	for key := range fields {
		switch key {
		case "level", "event", "service", "duration_ms", "status":
		default:
			return line, false
		}
	}
	read := func(key string) string {
		var value string
		if json.Unmarshal(fields[key], &value) != nil || !plainTerminalText([]byte(value)) || strings.ContainsAny(value, "\r\n\t") {
			return ""
		}
		return value
	}
	event, service, level := read("event"), read("service"), read("level")
	if event == "" || service == "" || !(strings.HasPrefix(event, "rustrak.") || strings.HasPrefix(event, "health.")) {
		return line, false
	}
	entry := prismLogEntry{Namespace: service, Message: event}
	switch level {
	case "info":
	case "warn", "warning":
		entry.Level = Warning
	case "error":
		entry.Level = Error
	default:
		return line, false
	}
	if raw, ok := fields["duration_ms"]; ok {
		n, err := strconv.ParseFloat(string(raw), 64)
		if err != nil || n < 0 {
			return line, false
		}
		entry.Timing = string(raw) + "ms"
	}
	if raw, ok := fields["status"]; ok {
		n, err := strconv.Atoi(string(raw))
		if err != nil || n < 100 || n > 599 {
			return line, false
		}
		entry.Status = string(raw)
		if n >= 400 {
			entry.Level = Error
		} else if n >= 200 && n < 300 && level == "info" {
			entry.Level = Success
		}
	}
	return renderPrismLogEntry(entry, opts), true
}

var terminalFormatResult = regexp.MustCompile(`^Finished in (\S+) on ([0-9]+) files? using ([0-9]+) threads?\.$`)
var terminalPrismaResult = regexp.MustCompile(`^✔ Generated Prisma Client \(([^)]+)\) to (.+) in (\S+)$`)

func terminalBuildResult(line string, opts Options) (string, bool) {
	clean := strings.TrimRight(line, "\r\n")
	end := line[len(clean):]
	t := prismTerminal(opts.SemanticColors, opts.Color)
	if m := terminalFormatResult.FindStringSubmatch(clean); m != nil {
		return t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: "✓ OXFMT  ", Role: ui.Success}, ui.Span{Text: m[2] + " files · " + m[3] + " threads · ", Role: ui.Text}, ui.Span{Text: ui.MetadataGlyph(ui.IconDuration, opts.ASCIISymbols) + " " + m[1], Role: ui.Duration})) + end, true
	}
	if m := terminalPrismaResult.FindStringSubmatch(clean); m != nil {
		return t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: "✓ PRISMA  ", Role: ui.Success}, ui.Span{Text: "Client " + m[1] + " · ", Role: ui.Text}, ui.Span{Text: ui.MetadataGlyph(ui.IconDuration, opts.ASCIISymbols) + " " + m[3], Role: ui.Duration})) + end + "  " + t.Render(ui.Line(ui.Result, ui.Text, ui.Span{Text: m[2], Role: ui.File})) + end, true
	}
	return line, false
}

func terminalStepLabel(line string) string {
	clean := strings.TrimSpace(line)

	for _, delimiter := range []string{
		"===", "━━━", "---", "───", "———",
	} {
		if !strings.HasPrefix(clean, delimiter+" ") ||
			!strings.HasSuffix(clean, " "+delimiter) {
			continue
		}

		label := strings.TrimSpace(
			strings.TrimSuffix(
				strings.TrimPrefix(clean, delimiter),
				delimiter,
			),
		)

		if label != "" &&
			!strings.ContainsAny(label, "\r\n\t") {
			return label
		}
	}

	return ""
}
