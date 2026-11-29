//go:build !darwin && !linux && !freebsd && !openbsd && !netbsd

package main

import "io"

func terminalColumns(io.Writer) int {
	return 0
}
