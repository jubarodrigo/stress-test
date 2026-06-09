package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestRun_EndToEnd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })

	os.Args = []string{
		"stress-test",
		"--url=" + server.URL,
		"--requests=20",
		"--concurrency=4",
	}

	code := run([]string{
		"--url=" + server.URL,
		"--requests=20",
		"--concurrency=4",
	})
	if code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}
}

func TestRun_InvalidArgsReturnsError(t *testing.T) {
	code := run([]string{"--requests=10", "--concurrency=1"})
	if code != 1 {
		t.Fatalf("run() exit code = %d, want 1", code)
	}
}

func TestRun_ReportOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("fail") == "1" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	oldStdout := os.Stdout
	os.Stdout = w

	code := run([]string{
		"--url=" + server.URL,
		"--requests=4",
		"--concurrency=2",
	})

	w.Close()
	os.Stdout = oldStdout

	if code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}

	outBytes, _ := io.ReadAll(r)
	got := string(outBytes)
	for _, want := range []string{
		"Tempo total:",
		"Total de requests: 4",
		"Requests com status 200: 4",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q\n%s", want, got)
		}
	}
}
