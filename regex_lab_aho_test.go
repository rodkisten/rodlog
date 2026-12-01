package rodlog

import (
	"fmt"
	"strings"
	"testing"
)

// labAC is a dense ASCII automaton for benchmarking literal existence.
// Construction is excluded from matching benchmarks.
type labACNode struct {
	next [128]int
	fail int
	hit bool
}

type labAC []labACNode

func newLabAC(patterns []string) labAC {
	nodes := make(labAC, 1)
	for _, pattern := range patterns {
		state := 0
		for i := 0; i < len(pattern); i++ {
			c := pattern[i]
			if c >= 128 {
				panic("lab patterns must be ASCII")
			}
			if nodes[state].next[c] == 0 {
				nodes[state].next[c] = len(nodes)
				nodes = append(nodes, labACNode{})
			}
			state = nodes[state].next[c]
		}
		nodes[state].hit = true
	}
	queue := make([]int, 0, len(nodes))
	for _, child := range nodes[0].next {
		if child != 0 {
			queue = append(queue, child)
		}
	}
	for head := 0; head < len(queue); head++ {
		state := queue[head]
		failure := nodes[state].fail
		nodes[state].hit = nodes[state].hit || nodes[failure].hit
		for c, child := range nodes[state].next {
			if child == 0 {
				nodes[state].next[c] = nodes[failure].next[c]
				continue
			}
			nodes[child].fail = nodes[failure].next[c]
			queue = append(queue, child)
		}
	}
	return nodes
}

func (a labAC) match(line string) bool {
	state := 0
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c >= 128 {
			state = 0
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		state = a[state].next[c]
		if a[state].hit {
			return true
		}
	}
	return a[0].hit
}

func labCatalog(size int) []string {
	patterns := append([]string(nil), regexLabPatterns...)
	for len(patterns) < size {
		patterns = append(patterns, fmt.Sprintf("synthetic diagnostic %04d", len(patterns)))
	}
	return patterns
}

func labContains(patterns []string, line string) bool {
	line = strings.ToLower(line)
	for _, pattern := range patterns {
		if strings.Contains(line, pattern) {
			return true
		}
	}
	return false
}

func TestRegexLabAC(t *testing.T) {
	for _, size := range []int{8, 32, 128, 512, 1024} {
		patterns := labCatalog(size)
		a := newLabAC(patterns)
		for _, line := range append(append([]string(nil), regexLabCorpus...), strings.ToUpper(patterns[size-1]), "no match") {
			if a.match(line) != labContains(patterns, line) {
				t.Fatalf("catalog %d: mismatch for %q", size, line)
			}
		}
	}
	// A suffix match must survive failure-link traversal.
	if !newLabAC([]string{"he", "shepherd", "hers"}).match("SHE") {
		t.Fatal("missing suffix match")
	}
}

func BenchmarkRegexLabScaling(b *testing.B) {
	for _, size := range []int{8, 32, 128, 512, 1024} {
		patterns := labCatalog(size)
		a := newLabAC(patterns)
		for _, tc := range []struct {
			name, line string
		}{
			{"first", "ERROR: " + patterns[0]},
			{"last", "ERROR: " + patterns[size-1]},
			{"miss", "Progress: resolved 42, reused 40, downloaded 2, added 2"},
		} {
			for _, engine := range []struct {
				name string
				match func(string) bool
			}{
				{"contains", func(line string) bool { return labContains(patterns, line) }},
				{"aho", a.match},
			} {
				b.Run(fmt.Sprintf("%d/%s/%s", size, tc.name, engine.name), func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(int64(len(tc.line)))
					for i := 0; i < b.N; i++ {
						regexLabSink = engine.match(tc.line)
					}
				})
			}
		}
	}
}
