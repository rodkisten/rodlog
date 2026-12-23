package clipboard

import (
	"errors"
	"os"

	"golang.org/x/term"
)

func IsTTY(file *os.File) bool {
	return file != nil &&
		term.IsTerminal(int(file.Fd()))
}

func OpenTTY() (*os.File, error) {
	file, err := os.OpenFile(
		"/dev/tty",
		os.O_WRONLY,
		0,
	)

	if err != nil {
		return nil, err
	}

	if !IsTTY(file) {
		file.Close()

		return nil, errors.New(
			"/dev/tty is not a terminal",
		)
	}

	return file, nil
}
