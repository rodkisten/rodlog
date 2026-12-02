package matching

import (
	"math"
	"strings"
	"unicode/utf8"
)

const (
	minSuggestRunes = 3
	twoEditMinRunes = 7
	minSuggestScore = 0.46
	minScoreMargin  = 0.12
)

// Suggest returns a conservative single correction, never an execution decision.
// Thresholds are heuristic and should be tuned against a real typo corpus.
func Suggest(query string, candidates []string) string {
	n := utf8.RuneCountInString(query)
	if n < minSuggestRunes || n > maxQueryRunes {
		return ""
	}

	// Permit two edits only for longer words. Reject distant candidates
	// regardless of contextual or prefix bonuses.
	maxEdits := 1
	if n >= twoEditMinRunes {
		maxEdits = 2
	}

	// Normalize once and reuse the distance matrix across the catalog.
	a := []rune(strings.ToLower(query))
	var scratch distanceScratch
	best := Result{Score: -1}
	second := Result{Score: -1}
	seen := make(map[string]struct{}, len(candidates))

	for _, name := range candidates {
		if strings.EqualFold(query, name) {
			return ""
		}

		nameLen := utf8.RuneCountInString(name)
		if nameLen == 0 || nameLen > maxQueryRunes || abs(n-nameLen) > maxEdits {
			continue
		}

		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}

		r := scoreRunes(a, []rune(key), Candidate{Name: name, Context: 1}, &scratch)
		if r.Distance == 0 || (r.Distance > maxEdits && !(r.Distance == 2 && shortKeyboardSlip(a, []rune(key)))) {
			continue
		}

		// Keep short-word single edits eligible even without a common prefix.
		if r.Score < minSuggestScore {
			continue
		}

		if r.Score > best.Score {
			second, best = best, r
		} else if r.Score > second.Score {
			second = r
		}
	}

	if best.Name == "" || (second.Name != "" && math.Abs(best.Score-second.Score) < minScoreMargin) {
		return ""
	}

	return best.Name
}

// shortKeyboardSlip admits a narrow two-edit pattern: a transposition plus
// one neighboring-key substitution. Preserve the normal score and margin.
func shortKeyboardSlip(a,b []rune) bool {
 if len(a)<4 || len(a)>6 || len(a)!=len(b) {return false}
 trial:=append([]rune(nil),a...)
 for i:=0;i+1<len(trial);i++ {
  if trial[i]==trial[i+1] {continue}
  trial[i],trial[i+1]=trial[i+1],trial[i]
  match:=keyboardSimilarity(trial,b)==1
  trial[i],trial[i+1]=trial[i+1],trial[i]
  if match {return true}
 }
 return false
}
