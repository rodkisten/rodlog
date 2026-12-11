package rodlog

import (
	"bytes"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TerminalStream adds only SGR color to complete, plain terminal lines.
// Incomplete lines, control sequences and alternate screens remain lossless.
// It never delays a prompt while waiting for a newline.
type TerminalStream struct {
	Colors                     SemanticColors
	// Marker enables the session-scoped, invisible Zsh command protocol.
	Marker                     string
	Width                      func() int
	NoColor                    bool
	active, indicated          bool
	pending                    []byte
	partial, alternate, styled bool
	state                      byte
	sequence                   []byte
}

// TransformChunk preserves read boundaries when partial output must be forwarded.
func (s *TerminalStream) transformOutput(chunk []byte) []byte {
	var out bytes.Buffer
	for len(chunk) > 0 {
		n := bytes.IndexByte(chunk, '\n')
		complete := n >= 0
		if complete {
			n++
		} else {
			n = len(chunk)
		}
		part := chunk[:n]
		safe := !s.NoColor && complete && !s.partial && !s.alternate && !s.styled && s.state == 0
		for i, b := range part {
			if b == '\r' && i+1 < len(part) && part[i+1] == '\n' && s.state == 0 {
				continue
			}
			if !s.scan(b) {
				safe = false
			}
		}
		if safe && len(part) <= 8192 && plainTerminalText(part) {
			colored := highlightLineWithColors(string(part), s.Colors)
			if colored != string(part) && s.active && !s.indicated {
				out.WriteString(s.commandPill())
				s.indicated = true
			}
			out.WriteString(colored)
		} else {
			out.Write(part)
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
			}
		}
	}
}

// updateSGR recognizes standard reset-only sequences used by ZLE prompts.
// Unknown and enabling styles keep the conservative passthrough state until
// a full reset. Extended color components must never be treated as resets.
func (s *TerminalStream) updateSGR(params string) {
	if params == "" {
		s.styled = false
		return
	}
	for _, param := range strings.Split(params, ";") {
		switch param {
		case "", "0":
			s.styled = false
		case "22", "23", "24", "25", "27", "28", "29", "39", "49", "54", "55", "59":
			// Removing one attribute does not imply that others are inactive.
		default:
			s.styled = true
			return
		}
	}
}

// Copy forwards all bytes immediately, even if the upstream command never
// terminates its current line. No raw output is stored or persisted.
func (s *TerminalStream) Copy(dst io.Writer, src io.Reader) error {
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
