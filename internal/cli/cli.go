package cli

import (
	"flag"
	"fmt"
	"os"
)

// Options holds parsed command-line arguments.
type Options struct {
	URL         string
	Requests    int
	Concurrency int
}

// Parse reads and validates CLI flags.
func Parse(args []string) (Options, error) {
	fs := flag.NewFlagSet("stress-test", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	url := fs.String("url", "", "URL do serviço a ser testado")
	requests := fs.Int("requests", 0, "Número total de requisições")
	concurrency := fs.Int("concurrency", 0, "Número de chamadas simultâneas")

	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}

	opts := Options{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	}

	if err := opts.Validate(); err != nil {
		return Options{}, err
	}

	return opts, nil
}

// Validate checks that all required options are present and valid.
func (o Options) Validate() error {
	if o.URL == "" {
		return fmt.Errorf("--url is required")
	}
	if o.Requests <= 0 {
		return fmt.Errorf("--requests must be greater than zero")
	}
	if o.Concurrency <= 0 {
		return fmt.Errorf("--concurrency must be greater than zero")
	}
	return nil
}
