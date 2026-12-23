package clipboard

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func discardPendingInput(input io.Reader) error {
	file, ok := input.(*os.File)

	if !ok || !IsTTY(file) {
		return nil
	}

	for {
		err := unix.IoctlSetInt(
			int(file.Fd()),
			unix.TCFLSH,
			unix.TCIFLUSH,
		)

		if err == unix.EINTR {
			continue
		}

		return err
	}
}
