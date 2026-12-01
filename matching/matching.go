// Package matching ranks command-line corrections without executing candidates.
package matching

import (
	"math"
	"strings"
)

const (
	maxQueryRunes = 128

	weightSimilarity = 0.40
	weightPrefix     = 0.20
	weightContext    = 0.20
	weightKeyboard   = 0.10
	weightFrequency  = 0.10
)

// Candidate contains optional contextual signals; all weights are deterministic.
// Frequency is opt-in and never collected from shell history.
type Candidate struct {
	Name      string
	Context   float64 // 0..1: source confidence / applicability
	Frequency float64 // 0..1: caller-provided, never inferred
}

// Result describes a ranked candidate and its case-insensitive edit distance.
type Result struct {
	Name     string
	Score    float64
	Distance int
}

// Score implements a conservative hybrid: weighted Damerau-Levenshtein
// (40%), prefix (20%), context (20%), keyboard (10%) and frequency (10%).
// Missing optional signals contribute zero.
func Score(query string, candidate Candidate) Result {
	a := []rune(strings.ToLower(query))
	return scoreRunes(a, []rune(strings.ToLower(candidate.Name)), candidate, &distanceScratch{})
}

// scoreRunes accepts normalized inputs and caller-owned scratch storage.
func scoreRunes(a, b []rune, candidate Candidate, scratch *distanceScratch) Result {
	maxLen := max(len(a), len(b))
	if len(a) == 0 || len(b) == 0 || len(a) > maxQueryRunes || len(b) > maxQueryRunes {
		return Result{
			Name:     candidate.Name,
			Distance: maxLen,
		}
	}

	if slicesEqual(a, b) {
		return Result{
			Name:     candidate.Name,
			Score:    1,
			Distance: 0,
		}
	}

	distance := scratch.distance(a, b)
	n := float64(maxLen)

	similarity := math.Max(0, 1-float64(distance)/n)
	prefixScore := float64(commonPrefixLen(a, b)) / n
	keyboard := keyboardSimilarity(a, b)
	context := clamp(candidate.Context)
	frequency := clamp(candidate.Frequency)

	score := weightSimilarity*similarity +
		weightPrefix*prefixScore +
		weightContext*context +
		weightKeyboard*keyboard +
		weightFrequency*frequency

	return Result{
		Name:     candidate.Name,
		Score:    score,
		Distance: distance,
	}
}

// DamerauLevenshtein computes unrestricted Damerau distance, including
// insertions, deletions, substitutions and adjacent transpositions.
func DamerauLevenshtein(a, b string) int {
	return damerauLevenshteinRunes(
		[]rune(strings.ToLower(a)),
		[]rune(strings.ToLower(b)),
	)
}

func damerauLevenshteinRunes(x, y []rune) int {
	var scratch distanceScratch
	return scratch.distance(x, y)
}

// distanceScratch owns temporary storage for sequential comparisons.
// It is not shared across calls or goroutines.
type distanceScratch struct {
	cells []int
	last  map[rune]int
}

func (s *distanceScratch) distance(x, y []rune) int {
	n, m := len(x), len(y)
	if n == 0 {
		return m
	}
	if m == 0 {
		return n
	}

	inf := n + m
	stride := m + 2
	size := (n + 2) * stride
	if cap(s.cells) < size {
		s.cells = make([]int, size)
	}
	// Every cell read by the recurrence is initialized in this call.
	cells := s.cells[:size]

	cells[0] = inf
	for i := 0; i <= n; i++ {
		cells[(i+1)*stride] = inf
		cells[(i+1)*stride+1] = i
	}
	for j := 0; j <= m; j++ {
		cells[j+1] = inf
		cells[stride+j+1] = j
	}

	if s.last == nil {
		s.last = make(map[rune]int, n)
	} else {
		clear(s.last)
	}
	last := s.last
	for i := 1; i <= n; i++ {
		match := 0
		for j := 1; j <= m; j++ {
			prev := last[y[j-1]]
			prevInRow := match

			cost := 1
			if x[i-1] == y[j-1] {
				cost = 0
				match = j
			}

			transpositionCost := cells[prev*stride+prevInRow] + (i - prev - 1) + 1 + (j - prevInRow - 1)
			cells[(i+1)*stride+j+1] = min(
				cells[i*stride+j]+cost,
				cells[(i+1)*stride+j]+1,
				cells[i*stride+j+1]+1,
				transpositionCost,
			)
		}
		last[x[i-1]] = i
	}

	return cells[(n+1)*stride+m+1]
}

type keyCoord struct {
	row, col int
}

var qwertyCoords = func() map[rune]keyCoord {
	rows := []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}
	coords := make(map[rune]keyCoord, 26)
	for r, row := range rows {
		for c, ch := range row {
			coords[ch] = keyCoord{row: r, col: c}
		}
	}
	return coords
}()

// keyboardSimilarity recognizes the proximity of a single wrong QWERTY key.
// It deliberately never reads the user's keyboard settings.
func keyboardSimilarity(a, b []rune) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	different := 0
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		different++
		if different > 1 || !neighbors(a[i], b[i]) {
			return 0
		}
	}

	if different == 1 {
		return 1
	}
	return 0
}

func neighbors(a, b rune) bool {
	ca, okA := qwertyCoords[a]
	cb, okB := qwertyCoords[b]
	if !okA || !okB {
		return false
	}
	return abs(ca.row-cb.row) <= 1 && abs(ca.col-cb.col) <= 1
}

func commonPrefixLen(a, b []rune) int {
	limit := min(len(a), len(b))
	prefix := 0
	for prefix < limit && a[prefix] == b[prefix] {
		prefix++
	}
	return prefix
}

func slicesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func clamp(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
