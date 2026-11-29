package rodlog

import (
	"regexp"
	"strings"
)

const commandSurfaceBackground = "48;2;38;40;48"

var durationTokenPattern = regexp.MustCompile(`\b\d+(?:\.\d+)?(?:ns|µs|us|ms|s|min|m|h)\b`)

// renderCommandSurface gives executable commands a quiet graphite layer while
// preserving semantic foreground colors. Reset sequences inside syntax tokens
// re-enter the surface so a colored flag cannot punch a black hole in the chip.
func renderCommandSurface(command string, opts Options) string {
	command = strings.TrimSpace(command)
	if command == "" || !opts.Color {
		return command
	}

	base := "\x1b[2;" + commandSurfaceBackground + "m"
	body := strings.ReplaceAll(command, "\x1b[0m", "\x1b[0m"+base)
	return base + " " + body + " \x1b[0m"
}

// splitDisplayedCommand recognizes common tool lifecycle command lines without
// mistaking test-runner markers for shell prompts.
func splitDisplayedCommand(line string) (prefix, command string, ok bool) {
	trimmed := strings.TrimSpace(line)
	for _, marker := range []string{"$ ", "> "} {
		if strings.HasPrefix(trimmed, marker) {
			command = strings.TrimSpace(strings.TrimPrefix(trimmed, marker))
			if command == "" {
				return "", "", false
			}
			return wrapANSI("2", strings.TrimSpace(marker)) + " ", command, true
		}
	}
	return "", "", false
}

// renderDuration is the canonical visual language for elapsed time. The clock
// stays faint so timing remains useful metadata instead of competing with status.
func renderDuration(value string, opts Options) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	icon := "◷"
	if opts.ASCIISymbols {
		icon = "time"
	}
	return wrapANSI("2", icon+" "+value)
}

func renderDurationSuffix(value string, opts Options) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return "  " + renderDuration(value, opts)
}

// decorateRenderedDurations catches timing tokens in renderers that do not own
// a structured duration field, including test runners and compiler chatter.
// SGR 22 disables only faint/bold intensity, preserving active foreground and
// background colors around the token.
func decorateRenderedDurations(rendered string, opts Options) string {
	if rendered == "" {
		return rendered
	}

	icon := "◷"
	if opts.ASCIISymbols {
		icon = "time"
	}

	matches := durationTokenPattern.FindAllStringIndex(rendered, -1)
	if len(matches) == 0 {
		return rendered
	}

	var out strings.Builder
	out.Grow(len(rendered) + len(matches)*12)
	cursor := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		prefix := rendered[:start]
		if strings.HasSuffix(prefix, "◷ ") || strings.HasSuffix(prefix, "time ") {
			continue
		}
		// SGR parameters can look exactly like durations, for example 90m,
		// 255m or 0m. Never decorate a token that starts inside a CSI sequence.
		if start > 0 && (rendered[start-1] == '[' || rendered[start-1] == ';') {
			continue
		}
		out.WriteString(rendered[cursor:start])
		out.WriteString("\x1b[2m")
		out.WriteString(icon)
		out.WriteByte(' ')
		out.WriteString(rendered[start:end])
		out.WriteString("\x1b[22m")
		cursor = end
	}
	out.WriteString(rendered[cursor:])
	return out.String()
}
