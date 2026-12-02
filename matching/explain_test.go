package matching
import "testing"
func TestExplain(t *testing.T) {
 rows:=Explain("pnpo",[]string{"pnpm","pnpo","abcd"})
 reasons:=map[string]string{}
 for _,r:=range rows {reasons[r.Name]=r.Reason}
 if reasons["pnpm"]!="eligible" || reasons["pnpo"]!="exact_match" || reasons["abcd"]!="edit_limit" {t.Fatalf("%v",rows)}
}
