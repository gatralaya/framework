package insights

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gatralaya/framework/internal/modules/tasks"
)

func TestParsePeriodCustomMaximum(t *testing.T) {
	request := func(end string) *http.Request {
		return httptest.NewRequest(
			http.MethodGet,
			"/api/insights?preset=custom&start=2024-01-01&end="+end,
			nil,
		)
	}

	if _, _, _, err := parsePeriod(request("2026-01-01")); err != nil {
		t.Fatalf("two-year custom period error = %v, want nil", err)
	}
	if _, _, _, err := parsePeriod(request("2026-01-02")); !errors.Is(err, errInsightsPeriodTooLong) {
		t.Fatalf("period over two years error = %v, want range-too-long error", err)
	}
	if _, _, _, err := parsePeriod(request("2023-12-31")); !errors.Is(err, tasks.ErrInvalidInsightsPeriod) {
		t.Fatalf("reversed custom period error = %v, want invalid-period error", err)
	}
}
