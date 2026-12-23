package main

import (
	"io"
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

func validFilterWidth(width int) bool {
	return width >= 12 && width <= 1000
}

func terminalFilterColumns(stdout io.Writer) int {
	if file, ok := stdout.(*os.File); ok {
		if size, err := unix.IoctlGetWinsize(
			int(file.Fd()),
			unix.TIOCGWINSZ,
		); err == nil && validFilterWidth(int(size.Col)) {
			return int(size.Col)
		}
	}

	if tty, err := os.Open("/dev/tty"); err == nil {
		defer tty.Close()

		if size, err := unix.IoctlGetWinsize(
			int(tty.Fd()),
			unix.TIOCGWINSZ,
		); err == nil && validFilterWidth(int(size.Col)) {
			return int(size.Col)
		}
	}

	if width, err := strconv.Atoi(
		os.Getenv("COLUMNS"),
	); err == nil && validFilterWidth(width) {
		return width
	}

	return terminalColumns(stdout)
}
