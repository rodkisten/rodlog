package main

import (
 "sort"
 "strings"
 "github.com/rodkisten/rodlog/matching"
)

// matchChoice orders candidates with stable ties and a deterministic source
// confidence. It does not read or store shell history.
func matchChoice(choice CommandChoice, typo string) matching.Result {
 context:=0.5
 switch choice.Source {
 case "help", "git inventory", "native diagnostic":context=1
 case "completion cache":context=0.9
 case "curated reference":context=0.8
 }
 return matching.Score(typo,matching.Candidate{Name:choice.Name,Context:context})
}
// Score each candidate once rather than allocating a distance matrix per sort comparison.
func rankedChoices(choices []CommandChoice, typo string) []CommandChoice {
	type scoredChoice struct {
		choice CommandChoice
		match matching.Result
	}
	scored := make([]scoredChoice, 0, len(choices))
	for _, choice := range choices {
		scored = append(scored, scoredChoice{choice, matchChoice(choice, typo)})
	}
	sort.SliceStable(scored, func(i, j int) bool {
		a, b := scored[i], scored[j]
		if a.match.Score != b.match.Score { return a.match.Score > b.match.Score }
		if a.match.Distance != b.match.Distance { return a.match.Distance < b.match.Distance }
		return strings.Compare(a.choice.Name, b.choice.Name) < 0
	})
	result := make([]CommandChoice, 0, min(6, len(scored)))
	for _, item := range scored[:min(6, len(scored))] {
		result = append(result, item.choice)
	}
	return result
}
