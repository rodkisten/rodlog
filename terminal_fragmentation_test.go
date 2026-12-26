package rodlog

import (
	"bytes"
	"fmt"
	"testing"
)

func TestTerminalSemanticFragmentation(t *testing.T) {
	const marker = "fragmentation-regression"

	begin := "\x1b]777;rodlog;" + marker + ";begin\x07"
	end := "\x1b]777;rodlog;" + marker + ";end\x07"

	payload := []byte(
		begin +
			"ERROR terminal_check\r\n" +
			"WARNING second\r\n" +
			"xyz_untouched\r\n" +
			end,
	)

	render := func(size int) []byte {
		stream := &TerminalStream{
			Marker: marker,
			NoPill: true,
		}

		var output bytes.Buffer

		reader := &managedFragmentReader{
			data: bytes.Clone(payload),
			size: size,
		}
		if err := stream.Copy(&output, reader); err != nil {
			t.Fatal(err)
		}

		return output.Bytes()
	}

	expected := render(len(payload))

	for _, token := range []string{
		"ERROR\x1b[0m terminal_check",
		"WARNING\x1b[0m second",
		"xyz_untouched\r\n",
	} {
		if !bytes.Contains(expected, []byte(token)) {
			t.Fatalf("invalid baseline: missing %q", token)
		}
	}

	for _, size := range []int{
		1, 2, 3, 5, 8, 16, 32, 64,
	} {
		t.Run(fmt.Sprintf("chunk-%d", size), func(t *testing.T) {
			actual := render(size)

			if !bytes.Equal(expected, actual) {
				t.Errorf(
					"fragmented output differs:\nwant %q\n got %q",
					expected,
					actual,
				)
			}
		})
	}
}
