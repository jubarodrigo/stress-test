package report_test

import (
	"strings"
	"testing"
	"time"

	"github.com/rodrigocavalhero/stress-test/internal/loadtest"
	"github.com/rodrigocavalhero/stress-test/internal/report"
)

func TestFormat_IncludesRequiredFields(t *testing.T) {
	t.Parallel()

	result := &loadtest.Result{
		TotalRequests: 10,
		StatusCodes: map[int]int{
			200: 7,
			404: 2,
			500: 1,
		},
		Duration: 1500 * time.Millisecond,
	}

	output := report.Format(result)

	checks := []string{
		"Tempo total: 1.5s",
		"Total de requests: 10",
		"Requests com status 200: 7",
		"Outros status HTTP:",
		"404: 2",
		"500: 1",
	}

	for _, want := range checks {
		if !strings.Contains(output, want) {
			t.Errorf("report missing %q\n%s", want, output)
		}
	}
}

func TestFormat_OnlySuccessResponses(t *testing.T) {
	t.Parallel()

	result := &loadtest.Result{
		TotalRequests: 5,
		StatusCodes:   map[int]int{200: 5},
		Duration:      100 * time.Millisecond,
	}

	output := report.Format(result)

	if !strings.Contains(output, "Requests com status 200: 5") {
		t.Errorf("unexpected report:\n%s", output)
	}
	if !strings.Contains(output, "Outros status HTTP: nenhum") {
		t.Errorf("expected no other status message, got:\n%s", output)
	}
}
