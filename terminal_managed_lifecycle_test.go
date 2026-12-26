package rodlog

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

type managedNonEmptyWriter struct {
	bytes.Buffer
}

func (w *managedNonEmptyWriter) Write(
	data []byte,
) (int, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("unexpected empty write")
	}

	return w.Buffer.Write(data)
}

func TestManagedLifecycleNoEmptyWrites(t *testing.T) {
	const begin = "\x1b]777;rodlog;lifecycle;begin\x07"
	const end = "\x1b]777;rodlog;lifecycle;end\x07"

	input := begin +
		"ERROR lifecycle\r\n" +
		"ordinary output\r\n" +
		end

	for _, activity := range []bool{false, true} {
		for _, size := range []int{1, 2, 7, 64} {
			name := fmt.Sprintf(
				"activity=%t/size=%d",
				activity,
				size,
			)

			t.Run(name, func(t *testing.T) {
				s := TerminalStream{
					Marker: "lifecycle",
					NoPill: !activity,
				}

				reader := &managedFragmentReader{
					data: []byte(input),
					size: size,
				}

				var out managedNonEmptyWriter
				var err error

				if activity {
					err = s.CopyWithActivity(&out, reader)
				} else {
					err = s.Copy(&out, reader)
				}

				if err != nil {
					t.Fatal(err)
				}

				if !strings.Contains(
					out.String(),
					"ERROR\x1b[0m lifecycle",
				) {
					t.Fatalf("missing color: %q", out.String())
				}

				if s.managedAssembly {
					t.Fatal("managed mode leaked")
				}

				if len(s.semanticPending) != 0 {
					t.Fatal("pending data after EOF")
				}
			})
		}
	}
}

func TestManagedLifecycleDirectImmediate(t *testing.T) {
	const begin = "\x1b]777;rodlog;lifecycle;begin\x07"

	for _, input := range []string{
		"E",
		"ERROR partial",
		"WARNING partial",
		"Password: ",
		"ok\texample/pkg",
	} {
		t.Run(input, func(t *testing.T) {
			s := TerminalStream{
				Marker: "lifecycle",
				NoPill: true,
			}

			s.TransformChunk([]byte(begin))

			got := s.TransformChunk([]byte(input))

			if string(got) != input {
				t.Fatalf(
					"direct output: got %q want %q",
					got,
					input,
				)
			}

			if len(s.semanticPending) != 0 {
				t.Fatal("direct output was buffered")
			}
		})
	}
}

type managedLifecycleShortWriter struct{}

func (managedLifecycleShortWriter) Write(
	data []byte,
) (int, error) {
	return len(data) - 1, nil
}

func TestManagedLifecycleShortWrite(t *testing.T) {
	s := TerminalStream{
		Marker: "lifecycle",
		NoPill: true,
	}

	err := s.Copy(
		managedLifecycleShortWriter{},
		strings.NewReader("ordinary\r\n"),
	)

	if err != io.ErrShortWrite {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.managedAssembly {
		t.Fatal("managed mode leaked after error")
	}
}
