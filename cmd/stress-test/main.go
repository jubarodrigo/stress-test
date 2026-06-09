package main

import (
	"context"
	"fmt"
	"os"

	"github.com/rodrigocavalhero/stress-test/internal/cli"
	"github.com/rodrigocavalhero/stress-test/internal/loadtest"
	"github.com/rodrigocavalhero/stress-test/internal/report"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	opts, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	result, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         opts.URL,
		Requests:    opts.Requests,
		Concurrency: opts.Concurrency,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 1
	}

	report.Write(os.Stdout, result)
	return 0
}
