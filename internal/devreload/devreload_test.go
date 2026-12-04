package devreload

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInjectPassthroughWhenDisabled(t *testing.T) {
	t.Setenv("GATRA_DEV", "")

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<html><body>halo</body></html>")
	})

	rec := httptest.NewRecorder()
	Inject(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if strings.Contains(rec.Body.String(), ScriptPath) {
		t.Fatalf("script tidak boleh disisipkan saat nonaktif: %q", rec.Body.String())
	}
	if got := rec.Body.String(); got != "<html><body>halo</body></html>" {
		t.Fatalf("body berubah: %q", got)
	}
}

func TestInjectAddsScriptToHTMLOnly(t *testing.T) {
	t.Setenv("GATRA_DEV", "1")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "<html><body>halo</body></html>")
	})
	mux.HandleFunc("GET /api", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	})
	handler := Inject(mux)

	htmlRec := httptest.NewRecorder()
	handler.ServeHTTP(htmlRec, httptest.NewRequest(http.MethodGet, "/", nil))
	want := `<script src="` + ScriptPath + `" defer></script></body>`
	if !strings.Contains(htmlRec.Body.String(), want) {
		t.Fatalf("script tidak disisipkan: %q", htmlRec.Body.String())
	}
	if !strings.Contains(htmlRec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("content-type salah: %q", htmlRec.Header().Get("Content-Type"))
	}

	jsonRec := httptest.NewRecorder()
	handler.ServeHTTP(jsonRec, httptest.NewRequest(http.MethodGet, "/api", nil))
	if strings.Contains(jsonRec.Body.String(), ScriptPath) {
		t.Fatalf("script tidak boleh masuk JSON: %q", jsonRec.Body.String())
	}
}

func TestReloadStreamReceivesBroadcast(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(handleReload))
	defer server.Close()

	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("koneksi SSE: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("content-type SSE salah: %q", got)
	}

	reader := bufio.NewReader(resp.Body)
	connected, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("baca sapaan: %v", err)
	}
	if !strings.HasPrefix(connected, ": connected") {
		t.Fatalf("sapaan tak terduga: %q", connected)
	}
	if blank, err := reader.ReadString('\n'); err != nil || strings.TrimSpace(blank) != "" {
		t.Fatalf("akhir sapaan tak terduga: %q (%v)", blank, err)
	}

	broadcast()

	event, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("baca event: %v", err)
	}
	if strings.TrimSpace(event) != "event: reload" {
		t.Fatalf("event tak terduga: %q", event)
	}
}
