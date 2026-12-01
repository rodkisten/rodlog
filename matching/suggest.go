package matching

import (
	"math"
	"strings"
	"unicode/utf8"
)

// Suggest returns a conservative single correction, never an execution decision.
// Thresholds are heuristic and should be tuned against a real typo corpus.
func Suggest(query string, candidates []string) string {
	n := utf8.RuneCountInString(query)
	if n < 3 || n > 128 {
		return ""
	}
	best, second := Result{Score: -1}, Result{Score: -1}
	seen := make(map[string]bool)
	for _, name := range candidates {
		if strings.EqualFold(query, name) {
			return ""
		}
		if seen[name] || name == "" || utf8.RuneCountInString(name) > 128 {
			continue
		}
		seen[name] = true
		r := Score(query, Candidate{Name: name, Context: 1})
		// Permit two edits only for longer words. Reject distant candidates
		// regardless of contextual or prefix bonuses.
		limit := 1
		if n >= 7 {
			limit = 2
		}
		if r.Distance > limit || r.Distance == 0 {
			continue
		}
		// Keep short-word single edits eligible even without a common prefix.
		if r.Score < .46 {
			continue
		}
		if r.Score > best.Score {
			second, best = best, r
		} else if r.Score > second.Score {
			second = r
		}
	}
	if best.Name == "" || (second.Name != "" && math.Abs(best.Score-second.Score) < .12) {
		return ""
	}
	return best.Name
}
