package main
import ("testing";"strings";"encoding/json")
func TestKitchenRodtuiArgs(t *testing.T){
 args:=kitchenRodtuiArgs(2,0,4,1,3,3,nil,[]recoveryResult{{Source:"fast",MS:1,Passed:true},{Source:"slow",MS:3,Passed:true}})
 if len(args)!=9||args[0]!="layout"{t.Fatalf("bad args: %v",args)}
 for i:=2;i<len(args);i+=2{
 _,raw,ok:=strings.Cut(args[i],":")
 if !ok||!json.Valid([]byte(raw)){t.Fatalf("invalid widget: %s",args[i])}
 }
 if strings.Index(args[8],"slow")>strings.Index(args[8],"fast"){t.Fatal("not ranked")}
}
