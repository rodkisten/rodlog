package rodlog

import (
	"bytes"
	"strings"
	"testing"
)

const assemblyMarker = "assembly-test"

func assemblyStream() *TerminalStream {
	s := &TerminalStream{
		Marker: assemblyMarker,
		NoPill: true,
	}
	s.TransformChunk([]byte(
		"\x1b]777;rodlog;" + assemblyMarker + ";begin\x07",
	))
	return s
}

func TestSemanticAssemblyUnknownPrompt(t *testing.T) {
	s := assemblyStream()

	input := "Password: "

	if got := string(s.TransformChunk([]byte(input))); got != input {
		t.Fatalf("prompt delayed: %q", got)
	}
}

func TestSemanticAssemblyCRLF(t *testing.T) {
	s := assemblyStream()
	s.managedAssembly = true

	var out bytes.Buffer

	for _, part := range []string{
		"ER", "ROR test\r", "\n",
		"WARN", "ING second\r", "\n",
	} {
		out.Write(s.TransformChunk([]byte(part)))
	}

	for _, token := range []string{
		"ERROR\x1b[0m test\r\n",
		"WARNING\x1b[0m second\r\n",
	} {
		if !strings.Contains(out.String(), token) {
			t.Fatalf("missing %q: %q", token, out.String())
		}
	}
}

func TestSemanticAssemblyControlBypass(t *testing.T) {
	s := assemblyStream()
	s.managedAssembly = true

	var out bytes.Buffer

	out.Write(s.TransformChunk([]byte("ERROR ")))
	out.Write(s.TransformChunk([]byte("\x1b[2K\r")))

	if got := out.String(); got != "ERROR \x1b[2K\r" {
		t.Fatalf("control output changed: %q", got)
	}
}

func TestSemanticAssemblyBounded(t *testing.T) {
	s := assemblyStream()
	s.managedAssembly = true

	input := "ERROR " + strings.Repeat("x", 9000)

	var out bytes.Buffer

	for i := range len(input) {
		out.Write(s.TransformChunk([]byte(input[i : i+1])))

		if len(s.semanticPending) >= terminalSemanticLimit {
			t.Fatal("semantic buffer exceeded limit")
		}
	}

	out.Write(s.flushSemanticPending())

	if out.String() != input {
		t.Fatal("oversized input was changed or lost")
	}
}

func TestSemanticAssemblyEOF(t *testing.T) {
	s := assemblyStream()

	var out bytes.Buffer

	if err := s.Copy(&out, strings.NewReader("ERROR partial")); err != nil {
		t.Fatal(err)
	}

	if out.String() != "ERROR partial" {
		t.Fatalf("EOF lost bytes: %q", out.String())
	}
}

func TestSemanticAssemblyCommandBoundary(t *testing.T) {
	s := assemblyStream()
	s.managedAssembly = true

	var out bytes.Buffer

	out.Write(s.TransformChunk([]byte("ERROR partial")))
	out.Write(s.TransformChunk([]byte(
		"\x1b]777;rodlog;" + assemblyMarker + ";end\x07",
	)))

	if out.String() != "ERROR partial" {
		t.Fatalf("boundary lost bytes: %q", out.String())
	}

	if len(s.semanticPending) != 0 {
		t.Fatal("pending data crossed command boundary")
	}
}
