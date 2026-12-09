package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
 "github.com/rodkisten/rodlog/ui"
)

func TestChromaThemeContract(t *testing.T){
 colors,err:=ParseSemanticColors(SemanticColors{OriginColors:map[string]string{"GO":"#00ADD8"}})
 if err!=nil{t.Fatal(err)}
 opts:=Options{Color:true,SemanticColors:colors,OriginColors:map[string]string{"GO":"35"}}
 got:=prismProcessBadge(opts,ui.Go,"ERROR",ui.Error)
 if !strings.Contains(got,"\x1b[35;1;7m")||!strings.Contains(got,"\x1b[31;1;7m"){t.Fatal(got)}
 if ansi.StringWidth(got)!=17{t.Fatal(got)}
 if colors.OriginColors["GO"]=="35"{t.Fatal("theme mutated")}
 if _,err:=ParseSemanticColors(SemanticColors{OriginColors:map[string]string{"GO":"not-a-color"}});err==nil{t.Fatal("invalid color accepted")}
}

func TestChromaPackagePlainContract(t *testing.T){
 input:="Done in 1.2s\n"
 got,ok:=renderPrismPackages(input,PNPM,Options{})
 if !ok||got!=input{t.Fatal(got)}
}
