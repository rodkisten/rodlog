package main
import ("testing";"slices")
func TestJoinedGitAmbiguity(t *testing.T) {
 got:=joinedGitCandidates("comkt",[]string{"commit","column","count","checkout","commit"})
 if !slices.Contains(got,"git commit"){t.Fatalf("missing commit: %v",got)}
 if len(joinedGitCandidates("zzzzz",[]string{"commit","column"}))!=0 {t.Fatal("unrelated match")}
}
