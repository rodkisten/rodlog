package pattern

import (
	"strings"
	"testing"
)

func TestBest(t *testing.T) {
	e, err := Compile([]string{"he", "shepherd", "hers", "she", "HE"})
	if err != nil { t.Fatal(err) }
	for line, want := range map[string]int{"SHE":0,"shepherd":0,"hers":0,"none":-1,"h🌻e":-1,"🌻HE":0} {
		if got := e.Best(line); got != want { t.Errorf("%q: got %d want %d",line,got,want) }
	}
	e, err = Compile([]string{"late","early"})
	if err != nil { t.Fatal(err) }
	if e.Best("early then late") != 0 { t.Fatal("priority must beat text position") }
}

func TestCompileInvalid(t *testing.T) {
	for _, p := range []string{"","ação"} {
		if _, err := Compile([]string{p}); err == nil { t.Fatalf("accepted %q",p) }
	}
}

func FuzzBest(f *testing.F) {
	patterns := []string{"he","shepherd","hers","permission denied","syntax error"}
	e, err := Compile(patterns)
	if err != nil { f.Fatal(err) }
	f.Add("SHE")
	f.Add("permission denied")
	f.Add("ordinary output")
	f.Fuzz(func(t *testing.T,line string) {
		if len(line)>65536 { t.Skip() }
		for i:=0;i<len(line);i++ { if line[i]>=128 { t.Skip() } }
		want := -1
		for i,p := range patterns {
			if strings.Contains(strings.ToLower(line),p) { want=i;break }
		}
		if got:=e.Best(line);got!=want { t.Fatalf("%q: got %d want %d",line,got,want) }
	})
}
