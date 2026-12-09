package ui

import "testing"

func TestLayoutComposition(t *testing.T) {
 terminal := Terminal{}
 a := StepLine("build")
 b := ResultLine(Success,"done")
 if got:=terminal.Render(Stack(1,a,b)); got!="build\n\ndone" { t.Fatalf("stack: %q",got) }
 if got:=terminal.Render(Inline(" · ",a,b)); got!="build · done" { t.Fatalf("inline: %q",got) }
 if got:=terminal.Render(Tree(a,StepLine("first\nmore"),b)); got!="build\n├─ first\n│  more\n╰─ done" { t.Fatalf("tree: %q",got) }
}
