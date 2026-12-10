package framework

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetricsEndpointIsRegistered(t *testing.T) {
	cfg := Default()
	cfg.DatabaseURL = filepath.Join(t.TempDir(), "app.db")
	app, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	recorder := httptest.NewRecorder()
	app.Mux().ServeHTTP(recorder, httptest.NewRequest("GET", "/internal/metrics", nil))
	if recorder.Code != 200 {
		t.Fatalf("status metrik = %d, want 200", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "gatra_db_file_size_bytes") {
		t.Fatalf("eksposisi metrik tidak memuat metrik database: %s", recorder.Body.String())
	}
}
