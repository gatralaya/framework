package metrics

import (
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRegistryExposition(t *testing.T) {
	registry := NewRegistry()
	counter := registry.Counter("gatra_test_requests_total", "jumlah request", "result")
	counter.With("ok").Inc()
	counter.With("ok").Add(2)
	gauge := registry.Gauge("gatra_test_handles", "jumlah handle")
	gauge.With().Set(7)
	histogram := registry.Histogram("gatra_test_duration_seconds", "durasi", []float64{0.1, 1}, "op")
	histogram.With("read").Observe(0.05)
	histogram.With("read").Observe(0.5)

	recorder := httptest.NewRecorder()
	registry.Handler().ServeHTTP(recorder, httptest.NewRequest("GET", "/internal/metrics", nil))
	body := recorder.Body.String()

	for _, want := range []string{
		"# TYPE gatra_test_requests_total counter",
		"gatra_test_requests_total{result=\"ok\"} 3",
		"# TYPE gatra_test_handles gauge",
		"gatra_test_handles 7",
		"# TYPE gatra_test_duration_seconds histogram",
		"gatra_test_duration_seconds_bucket{op=\"read\",le=\"0.1\"} 1",
		"gatra_test_duration_seconds_bucket{op=\"read\",le=\"1\"} 2",
		"gatra_test_duration_seconds_count{op=\"read\"} 2",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("eksposisi tidak mengandung %q\n%s", want, body)
		}
	}
	if got := recorder.Header().Get("Content-Type"); !strings.Contains(got, "text/plain") {
		t.Fatalf("Content-Type = %q", got)
	}
}

func TestConcurrentCounterIncrement(t *testing.T) {
	registry := NewRegistry()
	counter := registry.Counter("gatra_test_concurrent_total", "konkurensi").With()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Inc()
		}()
	}
	wg.Wait()
	if got := counter.Value(); got != 100 {
		t.Fatalf("counter = %d, want 100", got)
	}
}

func TestDefaultRegistryIsShared(t *testing.T) {
	var wg sync.WaitGroup
	var total atomic.Int64
	counter := Default().Counter("gatra_test_shared_total", "shared")
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.With("x").Inc()
			total.Add(1)
		}()
	}
	wg.Wait()
	if got := counter.With("x").Value(); got != total.Load() {
		t.Fatalf("counter bersama = %d, want %d", got, total.Load())
	}
}
