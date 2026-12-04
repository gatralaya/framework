package app

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// ReloadPath adalah endpoint SSE yang didengar script klien.
	ReloadPath = "/_dev/reload"
	// ScriptPath menyajikan script klien (dipasang otomatis ke HTML).
	ScriptPath = "/_dev/reload.js"

	scriptTag = `<script src="` + ScriptPath + `" defer></script>`
)

// Enabled melaporkan apakah live-reload aktif.
func Enabled() bool { return os.Getenv("GATRA_DEV") == "1" }

var (
	clientsMu sync.Mutex
	clients   = map[chan struct{}]struct{}{}

	stopOnce sync.Once
	stopCh   = make(chan struct{})
)

// Mount memasang endpoint SSE dan script klien.
// No-op saat live-reload tidak aktif.
func Mount(mux *http.ServeMux) {
	if !Enabled() {
		return
	}
	mux.HandleFunc("GET "+ReloadPath, handleReload)
	mux.HandleFunc("GET "+ScriptPath, handleScript)
}

// Stop memutus semua koneksi SSE agar graceful shutdown tidak menunggu
// koneksi streaming yang memang tidak pernah selesai.
func Stop() {
	stopOnce.Do(func() { close(stopCh) })
}

// Inject menyisipkan script live-reload ke setiap respons HTML. Saat
// live-reload tidak aktif, handler diteruskan tanpa perubahan.
func Inject(next http.Handler) http.Handler {
	if !Enabled() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/_dev/") || strings.HasPrefix(r.URL.Path, "/static/") {
			next.ServeHTTP(w, r)
			return
		}

		// Buffer respons agar bisa menyisipkan <script> sebelum </body>.
		bw := &bufferedWriter{header: make(http.Header), status: http.StatusOK}
		next.ServeHTTP(bw, r)

		body := bw.body.Bytes()
		contentType := bw.header.Get("Content-Type")
		if contentType == "" {
			contentType = http.DetectContentType(body)
		}
		if strings.Contains(contentType, "text/html") {
			body = bytes.Replace(body, []byte("</body>"), []byte(scriptTag+"</body>"), 1)
		}

		dst := w.Header()
		for key, values := range bw.header {
			dst[key] = values
		}
		dst.Set("Content-Type", contentType)
		// Panjang body berubah setelah penyisipan script.
		dst.Del("Content-Length")
		w.WriteHeader(bw.status)
		_, _ = w.Write(body)
	})
}

type bufferedWriter struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (b *bufferedWriter) Header() http.Header { return b.header }

func (b *bufferedWriter) WriteHeader(status int) {
	if status >= 200 {
		b.status = status
	}
}

func (b *bufferedWriter) Write(p []byte) (int, error) { return b.body.Write(p) }

func handleScript(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, reloadScript)
}

// reloadScript: koneksi SSE. Reconnect setelah putus (air restart) berarti
// server baru sudah siap → reload.
const reloadScript = `(function () {
  var seen = false;
  var reloadTimer = null;
  function connect() {
    var es = new EventSource("` + ReloadPath + `");
    es.onopen = function () {
      if (seen) {
        // Debounce reload agar tidak rapid-fire loop saat reconnect
        clearTimeout(reloadTimer);
        reloadTimer = setTimeout(function () { location.reload(); }, 500);
      }
      seen = true;
    };
    es.onerror = function () {
      es.close();
      setTimeout(connect, 400);
    };
    es.addEventListener("reload", function () {
      clearTimeout(reloadTimer);
      reloadTimer = setTimeout(function () { location.reload(); }, 500);
    });
  }
  connect();
})();`

func handleReload(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	// Koneksi SSE hidup lebih lama dari WriteTimeout server (10s).
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	_, _ = io.WriteString(w, ": connected\n\n")
	flusher.Flush()

	events := make(chan struct{}, 1)
	clientsMu.Lock()
	clients[events] = struct{}{}
	clientsMu.Unlock()
	defer func() {
		clientsMu.Lock()
		delete(clients, events)
		clientsMu.Unlock()
	}()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-stopCh:
			return
		case <-events:
			// Cek lagi apakah context sudah done sebelum write
			select {
			case <-r.Context().Done():
				return
			default:
			}
			_, _ = io.WriteString(w, "event: reload\ndata: 1\n\n")
			flusher.Flush()
		}
	}
}

func broadcast() {
	clientsMu.Lock()
	defer clientsMu.Unlock()
	for events := range clients {
		select {
		case events <- struct{}{}:
		default:
		}
	}
}
