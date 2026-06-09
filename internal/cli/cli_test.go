package cli_test

import (
	"strings"
	"testing"

	"github.com/rodrigocavalhero/stress-test/internal/cli"
)

func TestParse_ValidArgs(t *testing.T) {
	t.Parallel()

	opts, err := cli.Parse([]string{
		"--url=http://example.com",
		"--requests=100",
		"--concurrency=10",
	})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if opts.URL != "http://example.com" {
		t.Errorf("URL = %q, want http://example.com", opts.URL)
	}
	if opts.Requests != 100 {
		t.Errorf("Requests = %d, want 100", opts.Requests)
	}
	if opts.Concurrency != 10 {
		t.Errorf("Concurrency = %d, want 10", opts.Concurrency)
	}
}

func TestParse_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "missing url",
			args:    []string{"--requests=10", "--concurrency=1"},
			wantErr: "--url is required",
		},
		{
			name:    "invalid requests",
			args:    []string{"--url=http://example.com", "--requests=0", "--concurrency=1"},
			wantErr: "--requests must be greater than zero",
		},
		{
			name:    "invalid concurrency",
			args:    []string{"--url=http://example.com", "--requests=10", "--concurrency=0"},
			wantErr: "--concurrency must be greater than zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := cli.Parse(tt.args)
			if err == nil {
				t.Fatal("Parse() expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse() error = %q, want containing %q", err.Error(), tt.wantErr)
			}
		})
	}
}
