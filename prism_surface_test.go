package rodlog

import (
 "bytes"
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismSurface(t *testing.T) {
 var out bytes.Buffer
 sp:=newStreamProcessor(Options{Mode:Transform,Color:true,ViewportWidth:24},nil,&out)
 for _,line:=range []string{"\x1b[31;1;7m ERROR \x1b[0m a long exception message with several words\n","\x1b[31;1;7m ERROR \x1b[0m next\n"}{
  if err:=sp.emitPrism(line);err!=nil{t.Fatal(err)}
 }
 for _,line:=range strings.Split(out.String(),"\n"){if ansi.StringWidth(line)>24{t.Fatalf("wide line: %q",line)}}
}
