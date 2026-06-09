package loadtest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// Result holds aggregated metrics from a load test run.
type Result struct {
	TotalRequests int
	StatusCodes   map[int]int
	Duration      time.Duration
}

// Config defines parameters for a load test execution.
type Config struct {
	URL         string
	Requests    int
	Concurrency int
	Client      *http.Client
}

// Run executes the load test and returns aggregated results.
func Run(ctx context.Context, cfg Config) (*Result, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	client := cfg.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}

	start := time.Now()
	statusCodes := make(map[int]int)
	var mu sync.Mutex

	jobs := make(chan struct{}, cfg.Requests)
	for i := 0; i < cfg.Requests; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < cfg.Concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				if ctx.Err() != nil {
					return
				}

				status := doRequest(ctx, client, cfg.URL)
				mu.Lock()
				statusCodes[status]++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	return &Result{
		TotalRequests: cfg.Requests,
		StatusCodes:   statusCodes,
		Duration:      time.Since(start),
	}, nil
}

func doRequest(ctx context.Context, client *http.Client, url string) int {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()

	_, _ = io.Copy(io.Discard, resp.Body)

	return resp.StatusCode
}

func validateConfig(cfg Config) error {
	if cfg.URL == "" {
		return fmt.Errorf("url is required")
	}
	if cfg.Requests <= 0 {
		return fmt.Errorf("requests must be greater than zero")
	}
	if cfg.Concurrency <= 0 {
		return fmt.Errorf("concurrency must be greater than zero")
	}
	return nil
}
