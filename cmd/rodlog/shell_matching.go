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
 case "help":context=1
 case "completion cache":context=0.9
 case "curated reference":context=0.8
 }
 return matching.Score(typo,matching.Candidate{Name:choice.Name,Context:context})
}
func rankedChoices(choices []CommandChoice,typo string)[]CommandChoice{
 result:=append([]CommandChoice(nil),choices...)
 sort.SliceStable(result,func(i,j int)bool{
  a,b:=matchChoice(result[i],typo),matchChoice(result[j],typo)
  if a.Score!=b.Score{return a.Score>b.Score}
  if a.Distance!=b.Distance{return a.Distance<b.Distance}
  return strings.Compare(result[i].Name,result[j].Name)<0
 })
 return result[:min(6,len(result))]
}
