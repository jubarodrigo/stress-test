package report

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/rodrigocavalhero/stress-test/internal/loadtest"
)

// Write prints a detailed execution report to the given writer.
func Write(w io.Writer, result *loadtest.Result) {
	successCount := result.StatusCodes[200]

	fmt.Fprintf(w, "Tempo total: %s\n", result.Duration.Round(time.Millisecond))
	fmt.Fprintf(w, "Total de requests: %d\n", result.TotalRequests)
	fmt.Fprintf(w, "Requests com status 200: %d\n", successCount)

	otherCodes := otherStatusCodes(result.StatusCodes)
	if len(otherCodes) == 0 {
		fmt.Fprintln(w, "Outros status HTTP: nenhum")
		return
	}

	fmt.Fprintln(w, "Outros status HTTP:")
	for _, code := range otherCodes {
		fmt.Fprintf(w, "  %d: %d\n", code, result.StatusCodes[code])
	}
}

func otherStatusCodes(statusCodes map[int]int) []int {
	codes := make([]int, 0, len(statusCodes))
	for code := range statusCodes {
		if code == 200 {
			continue
		}
		codes = append(codes, code)
	}
	sort.Ints(codes)
	return codes
}

// Format returns the report as a string (useful for tests).
func Format(result *loadtest.Result) string {
	var b strings.Builder
	Write(&b, result)
	return b.String()
}
