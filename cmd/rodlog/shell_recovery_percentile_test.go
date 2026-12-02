package main
import "testing"
func TestRecoveryPercentile(t *testing.T) {
 values:=[]float64{1,2,3,4,5}
 for _,tc:=range []struct{p,want float64}{{0.5,3},{0.95,5},{0.99,5},{0,1},{1,5}} {
 if got:=recoveryPercentile(values,tc.p);got!=tc.want {t.Errorf("p=%v got %v want %v",tc.p,got,tc.want)}
 }
 if recoveryPercentile(nil,0.5)!=0 {t.Fatal("empty samples")}
}
