package framework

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

	if strings.Contains(rec.Body.String(), "EventSource") {
		t.Fatalf("script live-reload tidak boleh disisipkan saat nonaktif: %q", rec.Body.String())
	}
	if got := rec.Body.String(); got != "<html><body>halo</body></html>" {
		t.Fatalf("body berubah: %q", got)
	}
}

func TestInjectAddsInlineReloaderToHTMLOnly(t *testing.T) {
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
	body := htmlRec.Body.String()
	if !strings.Contains(body, "new EventSource(\""+ReloadPath+"\")") {
		t.Fatalf("reloader inline tidak disisipkan ke HTML: %q", body)
	}
	if !strings.Contains(body, "visibilitychange") {
		t.Fatalf("reloader inline tidak menangani visibility: %q", body)
	}
	if !strings.Contains(body, "pagehide") {
		t.Fatalf("reloader inline tidak melepas koneksi saat navigasi (pagehide): %q", body)
	}
	if !strings.Contains(htmlRec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("content-type salah: %q", htmlRec.Header().Get("Content-Type"))
	}

	jsonRec := httptest.NewRecorder()
	handler.ServeHTTP(jsonRec, httptest.NewRequest(http.MethodGet, "/api", nil))
	if strings.Contains(jsonRec.Body.String(), "EventSource") {
		t.Fatalf("reloader tidak boleh masuk JSON: %q", jsonRec.Body.String())
	}
}

// bacaSSE membuka stream /_dev/reload dan mengembalikan reader.
func bacaSSE(t *testing.T, serverURL string) (*http.Response, *bufio.Reader) {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(serverURL + ReloadPath)
	if err != nil {
		t.Fatalf("koneksi SSE: %v", err)
	}
	if got := resp.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("content-type SSE salah: %q", got)
	}
	return resp, bufio.NewReader(resp.Body)
}

func TestReloadStreamSendsHelloToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(handleReload))
	defer server.Close()

	resp, reader := bacaSSE(t, server.URL)
	defer func() { _ = resp.Body.Close() }()

	// Baris pertama: "event: hello", lalu data token generasi.
	line, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("baca event hello: %v", err)
	}
	if strings.TrimSpace(line) != "event: hello" {
		t.Fatalf("event pertama tak terduga: %q", line)
	}
	token, err := reader.ReadString('\n')
	if err != nil {
		t.Fatalf("baca token: %v", err)
	}
	if want := "data: " + genToken; strings.TrimSpace(token) != want {
		t.Fatalf("token tak sesuai: %q, harap %q", token, want)
	}
}

func TestReloadStreamRotatesByTTL(t *testing.T) {
	previousTTL := streamTTL
	setStreamTTLForTest(150 * time.Millisecond)
	t.Cleanup(func() {
		setStreamTTLForTest(previousTTL)
	})

	server := httptest.NewServer(http.HandlerFunc(handleReload))
	defer server.Close()

	resp, reader := bacaSSE(t, server.URL)
	defer func() { _ = resp.Body.Close() }()

	// Konsumsi sapaan hello.
	for i := 0; i < 3; i++ {
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatalf("baca sapaan: %v", err)
		}
	}

	// Setelah streamTTL, server menutup stream (rotasi): Read → EOF.
	start := time.Now()
	_, err := reader.ReadString('\n')
	if err == nil {
		t.Fatal("stream tidak ditutup setelah TTL (konektor dapat memblokir pool)")
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("stream lambat ditutup: %v", elapsed)
	}
}

func TestStoppingReloadStreamDoesNotSendReloadEvent(t *testing.T) {
	previousStopCh, previousClients := stopCh, clients
	stopCh = make(chan struct{})
	clients = map[*http.Request]struct{}{}
	t.Cleanup(func() {
		stopCh, clients = previousStopCh, previousClients
	})

	server := httptest.NewServer(http.HandlerFunc(handleReload))
	defer server.Close()

	resp, reader := bacaSSE(t, server.URL)
	defer func() { _ = resp.Body.Close() }()

	// Konsumsi sapaan hello (2 baris + baris kosong).
	for i := 0; i < 3; i++ {
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatalf("baca sapaan: %v", err)
		}
	}

	close(stopCh)

	if event, err := reader.ReadString('\n'); err == nil {
		t.Fatalf("shutdown seharusnya memutus stream tanpa event reload: %q", event)
	}
}

// setStreamTTLForTest mengganti TTL stream (hanya untuk tes).
func setStreamTTLForTest(d time.Duration) {
	streamTTL = d
}
