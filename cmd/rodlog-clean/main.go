package main

import (
	"fmt"
	"os"

	"github.com/rodkisten/rodlog/internal/streamclean"
)

func main() {
	if len(os.Args) > 1 {
		if len(os.Args) == 2 &&
			os.Args[1] == "--help" {
			fmt.Println(
				"Usage: rodlog-clean < input > output",
			)

			return
		}

		fmt.Fprintln(
			os.Stderr,
			"rodlog-clean: unexpected arguments",
		)

		os.Exit(2)
	}

	if err := streamclean.Copy(
		os.Stdout,
		os.Stdin,
	); err != nil {
		fmt.Fprintln(os.Stderr, "rodlog-clean:", err)
		os.Exit(1)
	}
}
