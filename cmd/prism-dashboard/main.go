package main

import (
	"fmt"
	"os"

	"github.com/rodkisten/rodlog/prism/launcher"
)

func main() {
	if err := launcher.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
