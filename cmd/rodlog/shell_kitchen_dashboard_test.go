package main
import ("bytes";"strings";"testing")
func TestKitchenDashboard(t *testing.T){
 var b bytes.Buffer
 renderKitchenDashboard(&b,63,0,126,1,3,5,map[string]uint64{"path_memory_hits":60,"path_disk_hits":1})
 for _,want:=range []string{"63/63 passed","2.00 ms","PATH CACHE","100.0%","PROVIDER CACHE","All scenarios passed"}{if !strings.Contains(b.String(),want){t.Errorf("missing %q",want)}}
 if strings.Contains(b.String(),"\x1b"){t.Fatal("ANSI in buffered output")}
}
