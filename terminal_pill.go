package rodlog

import (
	"bytes"
	"strings"

	"github.com/mattn/go-runewidth"
)

// TransformChunk strips only the exact session-scoped command boundaries.
// The marker is invisible, and incomplete or unrelated OSC payloads are raw.
func (s *TerminalStream) TransformChunk(chunk []byte) []byte {
	if s.Marker == "" {
		return s.transformOutput(chunk)
	}
	begin := []byte("\x1b]777;rodlog;" + s.Marker + ";begin\x07")
	end := []byte("\x1b]777;rodlog;" + s.Marker + ";end\x07")
	contextPrefix := []byte(
		"\x1b]777;rodlog;" + s.Marker + ";cwd;",
	)
	if len(s.pending) > 0 {
		chunk = append(s.pending, chunk...)
		s.pending = nil
	}
	var out bytes.Buffer
	for len(chunk) > 0 {
		i, j := bytes.Index(chunk, begin), bytes.Index(chunk, end)
		k := bytes.Index(chunk, contextPrefix)

		if k >= 0 &&
			(i < 0 || k < i) &&
			(j < 0 || k < j) {

			out.Write(s.transformOutput(chunk[:k]))

			frame := chunk[k:]
			payload := frame[len(contextPrefix):]
			stop := bytes.IndexByte(payload, 7)

			if stop < 0 {
				if len(payload) <= maxContextPayload {
					s.pending = bytes.Clone(frame)
					break
				}

				out.Write(s.transformOutput(frame[:1]))
				chunk = frame[1:]
				continue
			}

			if stop <= maxContextPayload {
				s.applyContextEvent(string(payload[:stop]))
			}

			chunk = payload[stop+1:]
			continue
		}

		if i < 0 && j < 0 {
			keep := max(
				markerSuffix(chunk, begin),
				markerSuffix(chunk, end),
				markerSuffix(chunk, contextPrefix),
			)
			out.Write(s.transformOutput(chunk[:len(chunk)-keep]))
			s.pending = bytes.Clone(chunk[len(chunk)-keep:])
			break
		}
		isBegin := i >= 0 && (j < 0 || i < j)
		index, length := j, len(end)
		if isBegin {
			index, length = i, len(begin)
		}
		out.Write(s.transformOutput(chunk[:index]))
		if !isBegin && s.active && !s.NoColor && !s.NoPill &&
			(!s.partial || s.promptTail == [4]byte{' ', '\r', ' ', '\r'}) && !s.alternate && s.state == 0 && s.styles == 0 {
			out.WriteString(s.finishSemanticStep())
			summary := s.gitSummary.render(s.commandWidth(), s.Colors)
			out.WriteString(summary)
			if s.enhanced || summary != "" {
				out.WriteString(s.commandPill())
			}
		}
		if s.Recall != nil {
			if isBegin {
				s.Recall.Begin(false)
			} else if s.active {
				s.Recall.End(0, false)
			}
		}

		s.active, s.enhanced = isBegin, false
		s.sectionOrigin = ""
		s.inGitDiff = false
		s.activityUnsafe = false
		s.gitSummary = gitTerminalSummary{}
		// A preexec marker starts a new command after ZLE has rendered its
		// prompt. A partial prompt must not suppress the first output line.
		// Keep CSI/OSC and alternate-screen state intact.
		if isBegin && s.state == 0 && !s.alternate {
			s.partial = false
		}
		chunk = chunk[index+length:]
	}
	return out.Bytes()
}

func markerSuffix(data, marker []byte) int {
	// Every marker starts with ESC and contains no further ESC. Ordinary
	// keystrokes and text therefore need no suffix comparison at all.
	index := bytes.LastIndexByte(data, 0x1b)
	if index < 0 {
		return 0
	}
	n := len(data) - index
	if n < len(marker) && bytes.Equal(data[index:], marker[:n]) {
		return n
	}
	return 0
}

func (s *TerminalStream) commandWidth() int {
	width := 80
	if s.Width != nil {
		if actual := s.Width(); actual > 0 {
			width = actual
		}
	}
	return width
}

func (s *TerminalStream) commandPill() string {
	width := s.commandWidth()
	label := "┈┈┈  ⟮ rodlog ⟯  ┈┈┈"
	if runewidth.StringWidth(label) > width {
		label = "rodlog"
	}
	if runewidth.StringWidth(label) > width {
		return ""
	}
	padding := max(0, (width-runewidth.StringWidth(label))/2)
	return strings.Repeat(" ", padding) + "\x1b[2m" + label + "\x1b[0m\r\n"
}
