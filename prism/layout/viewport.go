package layout

import (
	"os"
	"strconv"

	"golang.org/x/sys/unix"
)

// ResolveWidth detects the terminal even when stdout is piped.
func ResolveWidth(requested int) int {
	detected := terminalWidth()

	if requested > 0 {
		if detected > 0 && requested > detected {
			return detected
		}
		return requested
	}

	if detected > 0 {
		return detected
	}

	return 40
}

func terminalWidth() int {
	for _, file := range []*os.File{
		os.Stdout,
		os.Stderr,
		os.Stdin,
	} {
		if width := fileWidth(file); width > 0 {
			return width
		}
	}

	if tty, err := os.Open("/dev/tty"); err == nil {
		defer tty.Close()

		if width := fileWidth(tty); width > 0 {
			return width
		}
	}

	if width, err := strconv.Atoi(os.Getenv("COLUMNS")); err == nil && width > 0 {
		return width
	}

	return 0
}

func fileWidth(file *os.File) int {
	size, err := unix.IoctlGetWinsize(
		int(file.Fd()),
		unix.TIOCGWINSZ,
	)

	if err != nil || size == nil {
		return 0
	}

	return int(size.Col)
}
