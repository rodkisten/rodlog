package main
import ("testing";"bytes")
func TestKitchenSinkCatalog(t *testing.T) {
 cases:=recoveryCases()
 if len(cases)!=74 {t.Fatalf("got %d cases",len(cases))}
 seen:=map[string]bool{}
 for _,c:=range cases {if seen[c.Source]{t.Fatalf("duplicate %q",c.Source)};seen[c.Source]=true}
 var out bytes.Buffer
 if runKitchenSink([]string{"--invalid"},&out,&out)!=2 {t.Fatal("invalid option accepted")}
}
