//go:build darwin || linux || freebsd || openbsd || netbsd

package main

import (
	"io"
	"os"

	"golang.org/x/sys/unix"
)

func terminalColumns(w io.Writer) int {
	file, ok := w.(*os.File)
	if !ok {
		return 0
	}
	size, err := unix.IoctlGetWinsize(int(file.Fd()), unix.TIOCGWINSZ)
	if err != nil || size == nil || size.Col == 0 {
		return 0
	}
	return int(size.Col)
}
