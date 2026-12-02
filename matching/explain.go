package matching

import (
 "sort"
 "strings"
 "unicode/utf8"
)

type Explanation struct {
 Name string `json:"name"`
 Score float64 `json:"score"`
 Distance int `json:"distance"`
 Reason string `json:"reason"`
}

// Explain reports the same eligibility gates used by Suggest.
func Explain(query string,names []string) []Explanation {
 n:=utf8.RuneCountInString(query)
 if n<minSuggestRunes || n>maxQueryRunes {return nil}
 maxEdits:=1
 if n>=twoEditMinRunes {maxEdits=2}
 a:=[]rune(strings.ToLower(query))
 var scratch distanceScratch
 seen:=map[string]bool{}
 out:=make([]Explanation,0)
 for _,name:=range names {
  key:=strings.ToLower(name)
  if seen[key] {continue}
  seen[key]=true
  b:=[]rune(key)
  if len(b)==0 || len(b)>maxQueryRunes || abs(n-len(b))>maxEdits {continue}
  r:=scoreRunes(a,b,Candidate{Name:name,Context:1},&scratch)
  reason:="eligible"
  switch {
  case r.Distance==0: reason="exact_match"
  case r.Distance>maxEdits && !(r.Distance==2 && shortKeyboardSlip(a,b)): reason="edit_limit"
  case r.Score<minSuggestScore: reason="score_below_minimum"
  }
  out=append(out,Explanation{name,r.Score,r.Distance,reason})
 }
 sort.SliceStable(out,func(i,j int)bool{
  if out[i].Score==out[j].Score {return out[i].Name<out[j].Name}
  return out[i].Score>out[j].Score
 })
 return out
}
