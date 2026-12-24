package framework

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status metrik = %d, want 401", recorder.Code)
	}
	// Endpoint sekarang privat, jadi tanpa sesi harus 401.
	_ = recorder.Body.String()
}
