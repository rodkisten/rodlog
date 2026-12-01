// Package pattern provides immutable ASCII literal matching for diagnostic prefilters.
package pattern

import "fmt"

// Engine is an immutable Aho-Corasick automaton. Its zero value matches nothing.
// Pattern IDs are their original indexes; lower IDs have higher priority.
type Engine struct {
	alphabet [128]uint8
	width int
	next []uint32
	best []int
}

func fold(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}

// Compile builds a compact alphabet and a dense transition table.
// Empty and non-ASCII patterns are rejected to keep matching semantics explicit.
func Compile(patterns []string) (*Engine, error) {
	e := &Engine{width: 1}
	for _, p := range patterns {
		if p == "" { return nil, fmt.Errorf("empty pattern") }
		for i := 0; i < len(p); i++ {
			c := fold(p[i])
			if c >= 128 { return nil, fmt.Errorf("non-ASCII pattern: %q", p) }
			if e.alphabet[c] == 0 {
				e.alphabet[c] = uint8(e.width)
				e.width++
			}
		}
	}
	add := func() uint32 {
		id := uint32(len(e.best))
		e.best = append(e.best, -1)
		e.next = append(e.next, make([]uint32, e.width)...)
		return id
	}
	add()
	for id, p := range patterns {
		var state uint32
		for i := 0; i < len(p); i++ {
			at := int(state)*e.width + int(e.alphabet[fold(p[i])])
			if e.next[at] == 0 {
				child := add()
				e.next[at] = child
			}
			state = e.next[at]
		}
		if e.best[state] < 0 { e.best[state] = id }
	}
	fail := make([]uint32, len(e.best))
	queue := make([]uint32, 0, len(e.best))
	for _, child := range e.next[:e.width] {
		if child != 0 { queue = append(queue, child) }
	}
	for head := 0; head < len(queue); head++ {
		state := queue[head]
		f := fail[state]
		if id := e.best[f]; id >= 0 && (e.best[state] < 0 || id < e.best[state]) {
			e.best[state] = id
		}
		for c := 0; c < e.width; c++ {
			at := int(state)*e.width+c
			fallback := e.next[int(f)*e.width+c]
			if child := e.next[at]; child != 0 {
				fail[child] = fallback
				queue = append(queue, child)
			} else {
				e.next[at] = fallback
			}
		}
	}
	return e, nil
}

// Best returns the highest-priority matching pattern ID, or -1.
// ASCII letters are folded; non-ASCII bytes break a potential match.
// Matching does not allocate or mutate the engine.
func (e *Engine) Best(line string) int {
	if e == nil || len(e.best) == 0 { return -1 }
	var state uint32
	best := -1
	for i := 0; i < len(line); i++ {
		c := fold(line[i])
		if c >= 128 { state = 0; continue }
		state = e.next[int(state)*e.width+int(e.alphabet[c])]
		if id := e.best[state]; id >= 0 && (best < 0 || id < best) {
			best = id
			if best == 0 { return best }
		}
	}
	return best
}

// States returns the number of automaton states.
func (e *Engine) States() int { return len(e.best) }

// TableBytes returns the logical size of the transition table, excluding overhead.
func (e *Engine) TableBytes() int { return len(e.next)*4 }
