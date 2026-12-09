package rodlog

import (
 "strings"
 "testing"
 "github.com/charmbracelet/x/ansi"
)

func TestPrismLargeSourceGutter(t *testing.T) {
 d := &Diagnostic{Line:10000,Column:2}
 got := strings.Split(ansi.Strip(renderSourceWindow(d,[]string{"界x"},SyntaxTheme{},10000)),"\n")
 if len(got)<2 { t.Fatal(got) }
 if strings.Index(got[0],"|") != strings.Index(got[1],"|") { t.Fatalf("gutters: %q",got) }
 if ansi.StringWidth(got[0][:strings.Index(got[0],"x")]) != ansi.StringWidth(got[1][:strings.Index(got[1],"^")]) { t.Fatalf("caret: %q",got) }
}
