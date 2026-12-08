package rodlog

import "testing"

func TestPrismSpacing(t *testing.T) {
 var s prismSpacing
 a := "\x1b[34;1;7m INFO    \x1b[0m Ready\n"
 b := "\x1b[31;1;7m ERROR   \x1b[0m Failed\n"
 if got:=string(s.apply([]byte(a))); got!=a { t.Fatalf("first: %q",got) }
 if got:=string(s.apply([]byte(b))); got!="\n"+b { t.Fatalf("adjacent: %q",got) }
 if got:=string(s.apply([]byte("\n"+a))); got!="\n"+a { t.Fatalf("existing gap: %q",got) }
}
