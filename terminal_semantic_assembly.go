package rodlog

import "bytes"

const terminalSemanticLimit = 8192

var terminalSemanticPrefixes = [][]byte{
	[]byte("ERROR "),
	[]byte("WARNING "),
}

// semanticCandidate identifies a bounded subset of
// diagnostic lines. Unknown prompts remain immediate.
func terminalLineCandidate(data []byte) bool {
	if len(data) == 0 ||
		len(data) >= terminalSemanticLimit {
		return false
	}

	for _, b := range data {
		if b < 32 && b != '\t' && b != '\r' {
			return false
		}
		if b == 127 {
			return false
		}
	}

	if i := bytes.IndexByte(data, '\r'); i >= 0 &&
		i != len(data)-1 {
		return false
	}

	return true
}

func semanticCandidate(data []byte) bool {
	if len(data) == 0 || len(data) >= terminalSemanticLimit {
		return false
	}

	for _, b := range data {
		if b < 32 && b != '\t' && b != '\r' {
			return false
		}
		if b == 127 {
			return false
		}
	}

	if i := bytes.IndexByte(data, '\r'); i >= 0 &&
		i != len(data)-1 {
		return false
	}

	for _, prefix := range terminalSemanticPrefixes {
		if bytes.HasPrefix(prefix, data) ||
			bytes.HasPrefix(data, prefix) {
			return true
		}
	}

	return false
}

func (s *TerminalStream) transformOutput(chunk []byte) []byte {
	if len(chunk) == 0 {
		return nil
	}

	if len(s.semanticPending) > 0 {
		chunk = append(s.semanticPending, chunk...)
		s.semanticPending = nil
	}

	if s.Marker == "" || !s.active || s.NoColor ||
		s.alternate || s.styles != 0 || s.state != 0 {
		return s.renderOutput(chunk)
	}

	// Preserve complete multi-line records and the
	// existing JSON and Git rendering contracts.
	last := bytes.LastIndexByte(chunk, '\n')

	var out bytes.Buffer

	if last >= 0 {
		out.Write(s.renderOutput(chunk[:last+1]))
		chunk = chunk[last+1:]
	}

	if len(chunk) == 0 {
		return out.Bytes()
	}

	if !s.partial && !s.alternate &&
		s.styles == 0 && s.state == 0 &&
		(s.managedAssembly && terminalLineCandidate(chunk)) {
		s.semanticPending = bytes.Clone(chunk)
	} else {
		out.Write(s.renderOutput(chunk))
	}

	return out.Bytes()
}

func (s *TerminalStream) flushSemanticPending() []byte {
	if len(s.semanticPending) == 0 {
		return nil
	}

	data := s.semanticPending
	s.semanticPending = nil

	return s.renderOutput(data)
}
