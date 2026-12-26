package rodlog

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

type managedFragmentReader struct {
	data []byte
	size int
}

func (r *managedFragmentReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}

	n := min(len(p), r.size, len(r.data))
	copy(p, r.data[:n])
	r.data = r.data[n:]

	return n, nil
}

func managedAssemblyFixture() string {
	return "\x1b]777;rodlog;managed-test;begin\x07" +
		"On branch mixed_branch\r\n" +
		"ok\texample/pkg\t(cached)\r\n" +
		"ERROR terminal_check\r\n" +
		"WARNING second\r\n" +
		"xyz_untouched\r\n" +
		"\x1b]777;rodlog;managed-test;end\x07"
}

func TestManagedAssemblyFragmentation(t *testing.T) {
	input := managedAssemblyFixture()

	for _, links := range []bool{false, true} {
		for _, activity := range []bool{false, true} {
			render := func(size int) string {
				t.Helper()

				s := TerminalStream{
					Marker:        "managed-test",
					NoCommitLinks: !links,
					GitRemote:     "https://github.com/fixture/rodlog.git",
					NoPill:        !activity,
					Width:         func() int { return 80 },
				}

				var out bytes.Buffer

				reader := &managedFragmentReader{
					data: []byte(input),
					size: size,
				}

				var err error

				if activity {
					err = s.CopyWithActivity(&out, reader)
				} else {
					err = s.Copy(&out, reader)
				}

				if err != nil {
					t.Fatal(err)
				}

				if len(s.semanticPending) != 0 {
					t.Fatal("pending bytes after EOF")
				}

				return out.String()
			}

			want := render(len(input))

			for _, token := range []string{
				"ok\texample/pkg\t(cached)\x1b[0m",
				"ERROR\x1b[0m terminal_check",
				"WARNING\x1b[0m second",
			} {
				if !strings.Contains(want, token) {
					t.Fatalf("baseline missing %q", token)
				}
			}

			for size := 1; size <= 128; size++ {
				got := render(size)

				if got != want {
					t.Fatalf(
						"links=%t activity=%t chunk=%d\nwant %q\ngot %q",
						links, activity, size, want, got,
					)
				}
			}
		}
	}
}

func TestManagedAssemblyIdleFlush(t *testing.T) {
	for _, activity := range []bool{false, true} {
		input, writer := io.Pipe()
		output, reader := io.Pipe()

		s := TerminalStream{
			Marker: "idle-test",
			NoPill: !activity,
		}

		done := make(chan error, 1)

		go func() {
			var err error

			if activity {
				err = s.CopyWithActivity(reader, input)
			} else {
				err = s.Copy(reader, input)
			}

			reader.Close()
			done <- err
		}()

		result := make(chan string, 1)

		go func() {
			buf := make([]byte, 64)
			n, _ := output.Read(buf)
			result <- string(buf[:n])
		}()

		go func() {
			io.WriteString(
				writer,
				"\x1b]777;rodlog;idle-test;begin\x07"+
					"Password: ",
			)
		}()

		select {
		case got := <-result:
			if got != "Password: " {
				t.Errorf("idle flush changed output: %q", got)
			}
		case <-time.After(2 * time.Second):
			t.Error("idle output was not flushed")
		}

		writer.Close()
		output.Close()
		input.Close()

		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("copy did not terminate")
		}
	}
}

func TestManagedAssemblyControlAndEOF(t *testing.T) {
	input := "\x1b]777;rodlog;managed-test;begin\x07" +
		"Password: \x1b[2K\r" +
		"ordinary partial output"

	s := TerminalStream{
		Marker: "managed-test",
		NoPill: true,
	}

	var out bytes.Buffer

	err := s.Copy(&out, &managedFragmentReader{
		data: []byte(input),
		size: 1,
	})

	if err != nil {
		t.Fatal(err)
	}

	want := "Password: \x1b[2K\rordinary partial output"

	if got := out.String(); got != want {
		t.Fatalf("control/EOF mismatch: %q", got)
	}
}

func TestManagedAssemblyRawBypass(t *testing.T) {
	input := "ERROR one\r\n" +
		"ok\texample/pkg\t(cached)\r\n" +
		"partial"

	s := TerminalStream{
		Marker:  "raw-test",
		NoColor: true,
	}

	var out bytes.Buffer

	if err := s.Copy(&out, strings.NewReader(input)); err != nil {
		t.Fatal(err)
	}

	if got := out.String(); got != input || ansi.Strip(got) != input {
		t.Fatalf("raw output changed: %q", got)
	}
}
