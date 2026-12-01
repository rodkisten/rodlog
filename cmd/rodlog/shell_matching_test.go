package main

import (
 "testing"
 "github.com/rodkisten/rodlog/matching"
)
func TestHybridCommandRanking(t *testing.T){
 choices:=[]CommandChoice{{Name:"deploy",Source:"help"},{Name:"status",Source:"curated reference"},{Name:"stash",Source:"help"}}
 got:=rankedChoices(choices,"statsu")
 if got[0].Name!="status"{t.Fatalf("unexpected ranking: %+v",got)}
 if matching.DamerauLevenshtein("statsu","status")!=1{t.Fatal("transposition should cost one")}
}
func TestRankedChoicesEmpty(t *testing.T){
 if len(rankedChoices(nil,"oops"))!=0{t.Fatal("unexpected choices")}
}
func TestRankedChoicesDoesNotMutateInput(t *testing.T){
 choices:=[]CommandChoice{{Name:"deploy"},{Name:"status"}}
 _=rankedChoices(choices,"statsu")
 if choices[0].Name!="deploy"{t.Fatal("input mutated")}
}
