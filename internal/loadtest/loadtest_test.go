package loadtest_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rodrigocavalhero/stress-test/internal/loadtest"
)

func TestRun_ExactRequestCount(t *testing.T) {
	t.Parallel()

	var received int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&received, 1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	const (
		total       = 100
		concurrency = 10
	)

	result, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         server.URL,
		Requests:    total,
		Concurrency: concurrency,
		Client:      server.Client(),
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.TotalRequests != total {
		t.Errorf("TotalRequests = %d, want %d", result.TotalRequests, total)
	}
	if int(received) != total {
		t.Errorf("server received %d requests, want %d", received, total)
	}
	if result.StatusCodes[200] != total {
		t.Errorf("status 200 count = %d, want %d", result.StatusCodes[200], total)
	}
}

func TestRun_StatusCodeDistribution(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/notfound":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)

	tests := []struct {
		name   string
		path   string
		status int
	}{
		{"ok", "/ok", http.StatusOK},
		{"not found", "/notfound", http.StatusNotFound},
		{"server error", "/error", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result, err := loadtest.Run(context.Background(), loadtest.Config{
				URL:         server.URL + tt.path,
				Requests:    5,
				Concurrency: 2,
				Client:      server.Client(),
			})
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			if result.StatusCodes[tt.status] != 5 {
				t.Errorf("status %d count = %d, want 5", tt.status, result.StatusCodes[tt.status])
			}
		})
	}
}

func TestRun_ConcurrencyRespected(t *testing.T) {
	t.Parallel()

	var current int32
	var maxConcurrent int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		active := atomic.AddInt32(&current, 1)
		defer atomic.AddInt32(&current, -1)

		for {
			prev := atomic.LoadInt32(&maxConcurrent)
			if active <= prev || atomic.CompareAndSwapInt32(&maxConcurrent, prev, active) {
				break
			}
		}

		time.Sleep(10 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	const concurrency = 3

	_, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         server.URL,
		Requests:    12,
		Concurrency: concurrency,
		Client:      server.Client(),
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if maxConcurrent > concurrency {
		t.Errorf("max concurrent requests = %d, want at most %d", maxConcurrent, concurrency)
	}
}

func TestRun_Validation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     loadtest.Config
		wantErr string
	}{
		{
			name:    "missing url",
			cfg:     loadtest.Config{Requests: 1, Concurrency: 1},
			wantErr: "url is required",
		},
		{
			name:    "invalid requests",
			cfg:     loadtest.Config{URL: "http://example.com", Requests: 0, Concurrency: 1},
			wantErr: "requests must be greater than zero",
		},
		{
			name:    "invalid concurrency",
			cfg:     loadtest.Config{URL: "http://example.com", Requests: 1, Concurrency: 0},
			wantErr: "concurrency must be greater than zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := loadtest.Run(context.Background(), tt.cfg)
			if err == nil {
				t.Fatal("Run() expected error, got nil")
			}
			if err.Error() != tt.wantErr {
				t.Errorf("Run() error = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestRun_RequestFailureCountsAsZero(t *testing.T) {
	t.Parallel()

	result, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         "http://127.0.0.1:1",
		Requests:    3,
		Concurrency: 2,
		Client:      &http.Client{Timeout: 100 * time.Millisecond},
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if result.StatusCodes[0] != 3 {
		t.Errorf("failed request count = %d, want 3", result.StatusCodes[0])
	}
}
