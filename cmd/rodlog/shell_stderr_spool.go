package main

import (
	"io"
	"os"
)

// stderrSpool bounds disk usage and switches to streaming on overflow.
// Capture failures must not change the child process exit status.
type stderrSpool struct {
	collector *stderrDiagnostics
	tail      *stderrTail
	file      *os.File
	output    io.Writer
	full      bool
	streaming bool
	size      int64
}

const stderrSpoolLimit = 16 * 1024 * 1024

func (s *stderrSpool) Write(p []byte) (int, error) {
	originalLen := len(p)
	if s.collector != nil {
		s.collector.write(p)
	}
	_, _ = s.tail.Write(p)
	if s.full || s.streaming {
		_, _ = s.output.Write(p)
	}
	if s.streaming || s.file == nil {
		return len(p), nil
	}
	if s.size+int64(len(p)) <= stderrSpoolLimit {
		n, err := s.file.Write(p)
		s.size += int64(n)
		if err == nil && n == len(p) {
			return len(p), nil
		}
		// Replay only the bytes already stored, then forward the remainder.
		p = p[n:]
	}
	if !s.full {
		if _, err := s.file.Seek(0, io.SeekStart); err == nil {
			_, _ = io.Copy(s.output, s.file)
		}
		_, _ = s.output.Write(p)
	}
	s.streaming = true
	return originalLen, nil
}
