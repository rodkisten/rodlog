package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/rodkisten/rodlog/completion"
)

func runCompletionIndex(args []string, stdout, stderr io.Writer) int {
	cfg := completion.DefaultConfig()
	flags := flag.NewFlagSet("completion-index", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.IntVar(&cfg.Workers, "workers", cfg.Workers, "parallel file readers")
	flags.IntVar(&cfg.MaxFiles, "max-files", cfg.MaxFiles, "maximum files")
	flags.Int64Var(&cfg.MaxFileBytes, "max-file-bytes", cfg.MaxFileBytes, "maximum bytes per file")
	output := flags.String("output", "", "atomically save index to this path")
	shards := flags.String("shards", "", "optional directory for direct command lookups")
	timeout := flags.Duration("timeout", 3*time.Second, "indexing deadline")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	index, err := completion.Build(ctx, flags.Args(), cfg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *shards != "" {
		if err := saveCompletionShards(*shards, index); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if *output == "" {
			return 0
		}
	}
	if *output != "" {
		if err := saveCompletionIndex(*output, index); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if err := json.NewEncoder(stdout).Encode(index); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
