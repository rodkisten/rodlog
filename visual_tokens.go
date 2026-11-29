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
	return base + body + "\x1b[0m"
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

	plain, offsets := visibleANSITextOffsets(rendered)
	matches := durationTokenPattern.FindAllStringIndex(plain, -1)
	if len(matches) == 0 {
		return rendered
	}

	icon := "◷"
	if opts.ASCIISymbols {
		icon = "time"
	}

	var out strings.Builder
	out.Grow(len(rendered) + len(matches)*12)
	cursor := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		if start < 0 || end <= start || end > len(offsets)-1 {
			continue
		}
		visiblePrefix := plain[:start]
		if strings.HasSuffix(visiblePrefix, "◷ ") || strings.HasSuffix(visiblePrefix, "time ") {
			continue
		}

		rawStart := offsets[start]
		// Duration tokens are ASCII. Using the raw offset of the final visible
		// byte keeps trailing SGR resets outside the dimmed timing span while
		// still preserving any ANSI sequences embedded inside the token.
		rawEnd := offsets[end-1] + 1
		if rawStart < cursor || rawEnd > len(rendered) {
			continue
		}

		out.WriteString(rendered[cursor:rawStart])
		out.WriteString("\x1b[2m")
		out.WriteString(icon)
		out.WriteByte(' ')
		out.WriteString(rendered[rawStart:rawEnd])
		out.WriteString("\x1b[22m")
		cursor = rawEnd
	}
	out.WriteString(rendered[cursor:])
	return out.String()
}

// visibleANSITextOffsets strips CSI/OSC control sequences logically while
// recording where each visible byte came from in the original ANSI stream.
// Duration detection therefore works on what the user sees, never on SGR
// parameters such as 38;2;86;95;137m.
func visibleANSITextOffsets(rendered string) (string, []int) {
	var plain strings.Builder
	offsets := make([]int, 0, len(rendered)+1)

	for i := 0; i < len(rendered); {
		if rendered[i] == 0x1b && i+1 < len(rendered) {
			switch rendered[i+1] {
			case '[':
				i += 2
				for i < len(rendered) {
					final := rendered[i]
					i++
					if final >= 0x40 && final <= 0x7e {
						break
					}
				}
				continue
			case ']':
				i += 2
				for i < len(rendered) {
					if rendered[i] == 0x07 {
						i++
						break
					}
					if rendered[i] == 0x1b && i+1 < len(rendered) && rendered[i+1] == '\\' {
						i += 2
						break
					}
					i++
				}
				continue
			}
		}

		offsets = append(offsets, i)
		plain.WriteByte(rendered[i])
		i++
	}
	offsets = append(offsets, len(rendered))
	return plain.String(), offsets
}
