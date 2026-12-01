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

type Result struct {
	Name     string
	Score    float64
	Distance int
}

// Score implements a conservative hybrid: weighted Damerau-Levenshtein
// (40%), prefix (20%), context (20%), keyboard (10%) and frequency (10%).
// Missing optional signals are neutral, not falsely treated as observed.
func Score(query string, candidate Candidate) Result {
	a := []rune(strings.ToLower(query))
	b := []rune(strings.ToLower(candidate.Name))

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

	distance := damerauLevenshteinRunes(a, b)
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
	n, m := len(x), len(y)
	if n == 0 {
		return m
	}
	if m == 0 {
		return n
	}

	inf := n + m
	stride := m + 2
	cells := make([]int, (n+2)*stride)

	cells[(0)*stride+(0)] = inf
	for i := 0; i <= n; i++ {
		cells[(i+1)*stride+(0)] = inf
		cells[(i+1)*stride+(1)] = i
	}
	for j := 0; j <= m; j++ {
		cells[(0)*stride+(j+1)] = inf
		cells[(1)*stride+(j+1)] = j
	}

	last := make(map[rune]int, n)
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

			transpositionCost := cells[(prev)*stride+(prevInRow)] + (i - prev - 1) + 1 + (j - prevInRow - 1)
			cells[(i+1)*stride+(j+1)] = min(
				cells[(i)*stride+(j)]+cost,
				cells[(i+1)*stride+(j)]+1,
				cells[(i)*stride+(j+1)]+1,
				transpositionCost,
			)
		}
		last[x[i-1]] = i
	}

	return cells[(n+1)*stride+(m+1)]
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
