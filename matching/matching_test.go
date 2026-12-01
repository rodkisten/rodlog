package matching

import "testing"

func TestDamerau(t *testing.T){
 for _,tc:=range []struct{a,b string;want int}{
  {"statsu","status",1},{"biuld","build",1},{"checkout","chekout",1},
  {"kitten","sitting",3},{"","go",2},{"go","go",0},{"CA","ABC",2},
 }{
  if got:=DamerauLevenshtein(tc.a,tc.b);got!=tc.want{t.Errorf("%q → %q: %d, want %d",tc.a,tc.b,got,tc.want)}
 }
}
func TestHybrid(t *testing.T){
 exact:=Score("status",Candidate{Name:"status"})
 typo:=Score("statsu",Candidate{Name:"status",Context:1})
 unrelated:=Score("statsu",Candidate{Name:"deploy",Context:1})
 if exact.Score!=1||typo.Score<=unrelated.Score{t.Fatalf("unexpected scores: %+v %+v %+v",exact,typo,unrelated)}
 if Score("git",Candidate{Name:"git",Context:99,Frequency:99}).Score!=1{t.Fatal("exact match should remain perfect")}
}
func BenchmarkDamerau(b *testing.B){for i:=0;i<b.N;i++{DamerauLevenshtein("subcomamnd","subcommand")}}
