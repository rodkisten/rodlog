package main

import "bytes"

const stderrTailLimit = 64 * 1024

// stderrTail retains a bounded suffix in chronological order using a ring.
// The start index identifies the oldest byte; data grows lazily until full.
type stderrTail struct {
	data    []byte
	start   int
	dropped int
	partial bool
}

func (t *stderrTail) Write(p []byte) (int, error) {
	n := len(p)
	if n >= stderrTailLimit {
		cut := n - stderrTailLimit
		if cut > 0 {
			t.partial = p[cut-1] != '\n'
		} else if len(t.data) > 0 {
			t.partial = t.data[(t.start+len(t.data)-1)%len(t.data)] != '\n'
		}
		t.dropped += len(t.data) + cut
		t.data = append(t.data[:0], p[cut:]...)
		t.start = 0
		return n, nil
	}

	// Fill unused capacity before overwriting the oldest retained bytes.
	fill := min(len(p), stderrTailLimit-len(t.data))
	t.data = append(t.data, p[:fill]...)
	p = p[fill:]
	if len(p) == 0 {
		return n, nil
	}

	// At this point the ring is full. Record the byte immediately
	// preceding the new logical start to detect a truncated line.
	t.partial = t.data[(t.start+len(p)-1)%stderrTailLimit] != '\n'
	first := copy(t.data[t.start:], p)
	copy(t.data, p[first:])
	t.start = (t.start + len(p)) % stderrTailLimit
	t.dropped += len(p)
	return n, nil
}

// orderedBytes returns the retained suffix in stream order. A wrapped ring
// requires a copy only when read, rather than on every incoming write.
func (t *stderrTail) orderedBytes() []byte {
	if t.start == 0 {
		return t.data
	}
	out := make([]byte, len(t.data))
	n := copy(out, t.data[t.start:])
	copy(out[n:], t.data[:t.start])
	return out
}

// completeLines excludes a leading fragment only when a line was cut.
func (t *stderrTail) completeLines() []byte {
	data := t.orderedBytes()
	if !t.partial {
		return data
	}
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return data[i+1:]
	}
	return nil
}
