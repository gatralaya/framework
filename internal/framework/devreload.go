package framework

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// ReloadPath adalah endpoint SSE live-reload yang didengar script
	// klien (inline, disisipkan Inject ke respons HTML).
	ReloadPath = "/_dev/reload"
)

// streamTTL memaksa rotasi koneksi SSE: setiap stream ditutup setelah TTL,
// EventSource klien membuka koneksi baru. Rotasi menjamin koneksi SSE tidak
// menempati slot pool per-host (6 di HTTP/1.1) selamanya, sehingga navigasi
// antar halaman tidak "pending" walau banyak tab dev terbuka. Uji TTL ini
// bisa mempersingkat lewat setStreamTTLForTest.
var streamTTL = 5 * time.Second

// genToken unik per proses server. Berubah setiap air restart — klien
// membandingkannya (event "hello") untuk memutuskan apakah harus reload.
var genToken = newGenToken()

func newGenToken() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return time.Now().UTC().Format("20060102150405.000")
	}
	return hex.EncodeToString(b)
}

// Enabled melaporkan apakah live-reload aktif.
func Enabled() bool { return os.Getenv("GATRA_DEV") == "1" }

var (
	clientsMu sync.Mutex
	clients   = map[chan struct{}]struct{}{}

	stopOnce sync.Once
	stopCh   = make(chan struct{})
)

// Mount memasang endpoint SSE ke mux. No-op saat live-reload tidak aktif.
func Mount(mux *http.ServeMux) {
	if !Enabled() {
		return
	}
	mux.HandleFunc("GET "+ReloadPath, handleReload)
}

// Stop memutus semua koneksi SSE aktif dan menunggu handler selesai, agar
// graceful shutdown tidak menunggu koneksi streaming yang tidak akan
// selesai. http.Server.Shutdown memang membatalkan request context (handler
// keluar lewat ctx.Done); fungsi ini memastikan map klien bersih dan
// idempoten bila dipanggil lebih dari sekali.
func Stop() {
	stopOnce.Do(func() { close(stopCh) })
	done := make(chan struct{})
	go func() {
		defer close(done)
		broadcast() // paksa handler keluar dari select (jika ada)
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			clientsMu.Lock()
			empty := len(clients) == 0
			clientsMu.Unlock()
			if empty {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
	}()
	select {
	case <-done:
	case <-time.After(4 * time.Second):
	}
}

// Inject menyisipkan script live-reload (inline, tanpa berkas terpisah) ke
// setiap respons HTML. Saat live-reload tidak aktif, handler diteruskan
// tanpa perubahan.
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
			body = bytes.Replace(body, []byte("</body>"), []byte(reloadScriptInline+"</body>"), 1)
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

// reloadScriptInline: klien live-reload per-dokumen.
//
//  1. "hello" membawa token generasi proses server. Token baru = proses
//     server baru (air restart) → reload dokumen.
//  2. Stream ber-TTL ditutup server secara berkala; EventSource otomatis
//     reconnect dan membandingkan token lagi. Koneksi pendek ini tidak
//     menumpuk di pool per-host → navigasi tidak "pending".
//  3. Tab yang disembunyikan (visibilitychange) menutup SSE-nya agar tab
//     latar tidak memakai slot koneksi sama sekali; saat tampil kembali,
//     koneksi dibuka dan token diperiksa (mungkin server sudah restart).
const reloadScriptInline = `<script>(function () {
  var es = null, gen = null, known = false, timer = null;
  function close() {
    if (es) { es.close(); es = null; }
  }
  function connect() {
    if (es || document.visibilityState !== "visible") return;
    es = new EventSource("` + ReloadPath + `");
    es.addEventListener("hello", function (e) {
      if (known && e.data !== gen) { close(); location.reload(); return; }
      gen = e.data;
      known = true;
    });
    es.addEventListener("reload", function () { close(); location.reload(); });
    es.onerror = function () { close(); timer = setTimeout(connect, 500); };
  }
  document.addEventListener("visibilitychange", function () {
    if (document.visibilityState === "visible") { connect(); } else { close(); }
  });
  // Saat tab pindah halaman, pelepas slot koneksi SEGERA (jangan tunggu TTL)
  // agar navigasi berikutnya tidak mengantri di pool per-host.
  document.addEventListener("pagehide", function () {
    if (timer) { clearTimeout(timer); timer = null; }
    close();
  });
  connect();
})();</script>`

func handleReload(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	// Koneksi SSE boleh hidup lebih lama dari WriteTimeout server (10s)
	// selama di bawah streamTTL; toh stream selalu berumur pendek.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	events := make(chan struct{}, 1)
	clientsMu.Lock()
	clients[events] = struct{}{}
	clientsMu.Unlock()
	defer func() {
		clientsMu.Lock()
		delete(clients, events)
		clientsMu.Unlock()
	}()

	// Daftarkan klien sebelum mengirim sapaan agar broadcast tidak hilang
	// ketika browser bereaksi segera setelah menerima event hello.
	_, _ = io.WriteString(w, "event: hello\ndata: "+genToken+"\n\n")
	flusher.Flush()

	ttl := time.NewTimer(streamTTL)
	defer ttl.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-stopCh:
			return
		case <-ttl.C:
			// Rotasi: tutup stream, klien membuka koneksi baru. Ini yang
			// mencegah koneksi SSE menempati pool per-host selamanya.
			return
		case <-events:
			// Cek lagi apakah context sudah done sebelum write.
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

// broadcast mengirim sinyal reload ke semua klien SSE aktif.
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
