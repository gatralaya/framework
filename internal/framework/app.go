// Package framework adalah seluruh inti framework Gatra: konfigurasi, database SQLite,
// router, middleware, SSR + i18n, live reload development, komposisi modul, dan server.
package framework

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// App adalah inti aplikasi yang menampung konfigurasi, database, dan server.
type App struct {
	cfg    Config
	db     *DB
	mux    *http.ServeMux
	server *http.Server
}

// New membuat aplikasi baru dari konfigurasi.
func New(cfg Config) (*App, error) {
	db, err := Open(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}

	a := &App{
		cfg: cfg,
		db:  db,
		mux: http.NewServeMux(),
	}

	a.server = &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           Logging(Recovery(Security(RequestID(Inject(a.mux))))),
		ReadHeaderTimeout: cfg.ReadTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	// Koneksi SSE live-reload (development) harus diputus saat shutdown agar
	// graceful shutdown tidak menunggu stream yang tidak pernah selesai.
	if Enabled() {
		a.server.RegisterOnShutdown(Stop)
	}

	return a, nil
}

// DB mengembalikan koneksi
func (a *App) DB() *DB {
	return a.db
}

// Mux mengembalikan ServeMux untuk pendaftaran rute.
func (a *App) Mux() *http.ServeMux {
	return a.mux
}

// RegisterMount meletakkan rute modul pada mux.
func (a *App) RegisterMount(g Group) {
	g.Mount(a.mux)
}

// Start menjalankan server dengan shutdown graceful.
func (a *App) Start() error {
	var ln net.Listener
	var err error
	if listeners, err2 := activationListeners(); err2 == nil && len(listeners) > 0 {
		ln = listeners[0]
		log.Printf("🚀 Server berjalan (socket activation) pada %s", a.cfg.Port)
	} else {
		ln, err = net.Listen("tcp", ":"+a.cfg.Port)
		if err != nil {
			return fmt.Errorf("gagal listen: %w", err)
		}
		log.Printf("🚀 Server berjalan pada http://localhost:%s", a.cfg.Port)
	}

	idleConnsClosed := make(chan struct{})
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		sig := <-sigCh
		log.Printf("\n🛑 Menerima %v. Shutdown graceful...", sig)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := a.server.Shutdown(ctx); err != nil {
			log.Printf("⚠️ Server paksa shutdown: %v", err)
		}
		if err := a.db.Close(); err != nil {
			log.Printf("⚠️ Tutup database: %v", err)
		}
		close(idleConnsClosed)
	}()

	if err := a.server.Serve(ln); err != http.ErrServerClosed {
		return fmt.Errorf("gagal melayani: %w", err)
	}

	<-idleConnsClosed
	return nil
}

// Shutdown memaksa penutupan server dan
func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}
	return a.db.Close()
}

// activationListeners mencoba mendapatkan listener dari systemd socket activation.
func activationListeners() ([]net.Listener, error) {
	return nil, nil
}
