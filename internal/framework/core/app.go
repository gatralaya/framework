// Package framework adalah seluruh inti framework Gatra: konfigurasi, database SQLite,
// router, middleware, SSR + i18n, live reload development, komposisi modul, dan server.
package framework

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gatralaya/framework/internal/framework/metrics"
)

// App adalah inti aplikasi yang menampung konfigurasi, database, dan server.
type App struct {
	cfg          Config
	db           *DB
	tenants      *TenantDatabaseResolver
	mux          *http.ServeMux
	userMux      *http.ServeMux
	server       *http.Server
	shutdownOnce sync.Once
	shutdownMu   sync.Mutex
	shutdownDone chan struct{}
	shutdownErr  error
	metricsStop  context.CancelFunc
}

// New membuat aplikasi baru dari konfigurasi.
func New(cfg Config) (*App, error) {
	db, err := Open(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}

	a := &App{
		cfg:          cfg,
		db:           db,
		tenants:      NewTenantDatabaseResolver(cfg.DatabaseURL, cfg.UserDatabaseDir),
		mux:          http.NewServeMux(),
		userMux:      http.NewServeMux(),
		shutdownDone: make(chan struct{}),
	}

	a.mountUserNamespace()

	// Route operasional dan aset bersama dimiliki framework, bukan modul fitur.
	a.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	a.mux.Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("static")))))

	// Metrik internal dipakai untuk memantau control DB, tenant, resolver, dan
	// disk tanpa menambah koneksi atau pekerjaan pada jalur request.
	a.mux.Handle("GET /internal/metrics", metrics.Handler())
	metricsCtx, metricsCancel := context.WithCancel(context.Background())
	a.metricsStop = metricsCancel
	go a.sampleFileSizes(metricsCtx)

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

// sampleFileSizes memperbarui metrik ukuran database dan WAL secara berkala.
func (a *App) sampleFileSizes(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		metrics.ObserveFileSizes("control", a.cfg.DatabaseURL)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// DB mengembalikan koneksi
func (a *App) DB() *DB {
	return a.db
}

// TenantDatabases mengembalikan resolver database SQLite per user.
func (a *App) TenantDatabases() *TenantDatabaseResolver {
	return a.tenants
}

// Config mengembalikan konfigurasi aplikasi.
func (a *App) Config() Config {
	return a.cfg
}

// Mux mengembalikan ServeMux untuk pendaftaran rute.
func (a *App) Mux() *http.ServeMux {
	return a.mux
}

// noCache menyetel Cache-Control agar bundle dan aset selalu diverifikasi ulang.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

// RegisterMount meletakkan rute modul pada mux.
func (a *App) RegisterMount(g Group) {
	g.Mount(a.mux)
}

// RegisterUserMount meletakkan rute modul pada mux ruang nama pengguna.
// Path rute tetap memakai awalan /{username}; dispatcher di mux utama
// meneruskan seluruh permintaan /{username}/... ke mux ini.
func (a *App) RegisterUserMount(g Group) {
	g.Mount(a.userMux)
}

// mountUserNamespace memasang satu dispatcher per method untuk path
// /{username}/... . Memakai satu pola catch-all menghindari konflik ServeMux
// antara rute publik (/static/, /docs/, /api/) dan rute dengan wildcard
// pada segmen pertama.
func (a *App) mountUserNamespace() {
	for _, method := range []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPatch,
		http.MethodDelete,
	} {
		m := method
		// Exact routes such as robots.txt must win instead of receiving ServeMux's slash redirect.
		a.mux.HandleFunc(m+" /{username}", http.NotFound)
		a.mux.HandleFunc(m+" /{username}/{rest...}", func(w http.ResponseWriter, r *http.Request) {
			if r.PathValue("username") == "api" {
				http.NotFound(w, r)
				return
			}
			a.userMux.ServeHTTP(w, r)
		})
	}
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
			_ = a.beginShutdownWithTimeout(context.Background(), context.Background(), a.moduleStopTimeout())
			return fmt.Errorf("gagal listen: %w", err)
		}
		log.Printf("🚀 Server berjalan pada http://localhost:%s", a.cfg.Port)
	}

	serveDone := make(chan struct{})
	defer close(serveDone)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		defer signal.Stop(sigCh)
		select {
		case sig := <-sigCh:
			log.Printf("\n🛑 Menerima %v. Shutdown graceful...", sig)
		case <-serveDone:
			return
		}

		serverCtx, serverCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer serverCancel()
		if err := a.beginShutdownWithTimeout(serverCtx, context.Background(), a.moduleStopTimeout()); err != nil {
			log.Printf("⚠️ Shutdown gagal: %v", err)
		}
	}()

	serveErr := a.server.Serve(ln)
	if serveErr != nil && serveErr != http.ErrServerClosed {
		serverCtx, serverCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer serverCancel()
		if shutdownErr := a.beginShutdownWithTimeout(serverCtx, context.Background(), a.moduleStopTimeout()); shutdownErr != nil {
			log.Printf("⚠️ Shutdown gagal: %v", shutdownErr)
		}
		<-a.shutdownDoneChannel()
		shutdownErr := a.shutdownError()
		if shutdownErr != nil {
			return fmt.Errorf("gagal melayani: %w", errors.Join(serveErr, shutdownErr))
		}
		return fmt.Errorf("gagal melayani: %w", serveErr)
	}
	if serveErr == http.ErrServerClosed {
		<-a.shutdownDoneChannel()
		if err := a.shutdownError(); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
	}
	return nil
}

// Shutdown memaksa penutupan server dan lifecycle. Context pemanggil mengatur
// drain server dan batas atas stop modul; stop modul dibatasi juga oleh
// moduleStopTimeout().
func (a *App) Shutdown(ctx context.Context) error {
	return a.beginShutdownWithTimeout(ctx, ctx, a.moduleStopTimeout())
}

// beginShutdown menjalankan cleanup server, modul, dan database tepat satu kali.
func (a *App) beginShutdown(serverCtx context.Context) error {
	return a.beginShutdownWithTimeout(serverCtx, context.Background(), a.moduleStopTimeout())
}

// beginShutdownWithTimeout membuat context stop modul setelah drain HTTP selesai.
func (a *App) beginShutdownWithTimeout(serverCtx, moduleBase context.Context, moduleTimeout time.Duration) error {
	done := a.shutdownDoneChannel()
	a.shutdownOnce.Do(func() {
		if a.metricsStop != nil {
			a.metricsStop()
		}
		var shutdownErr error
		serverStopped := true
		if a.server != nil {
			if err := a.server.Shutdown(serverCtx); err != nil && shutdownErr == nil {
				shutdownErr = fmt.Errorf("shutdown server: %w", err)
				serverStopped = false
			}
		}
		moduleCtx, moduleCancel := context.WithTimeout(moduleBase, moduleTimeout)
		defer moduleCancel()
		modulesStopped := true
		if err := a.StopModules(moduleCtx); err != nil {
			modulesStopped = false
			if shutdownErr == nil {
				shutdownErr = fmt.Errorf("stop modules: %w", err)
			}
		}
		if serverStopped && modulesStopped && a.db != nil {
			if a.tenants != nil {
				if err := a.tenants.Close(moduleCtx); err != nil && shutdownErr == nil {
					shutdownErr = fmt.Errorf("close tenant databases: %w", err)
				}
			}
			if err := a.db.Close(); err != nil && shutdownErr == nil {
				shutdownErr = fmt.Errorf("close database: %w", err)
			}
		}
		a.shutdownMu.Lock()
		a.shutdownErr = shutdownErr
		a.shutdownMu.Unlock()
		close(done)
	})
	<-done
	a.shutdownMu.Lock()
	defer a.shutdownMu.Unlock()
	return a.shutdownErr
}

func (a *App) shutdownDoneChannel() chan struct{} {
	a.shutdownMu.Lock()
	defer a.shutdownMu.Unlock()
	if a.shutdownDone == nil {
		a.shutdownDone = make(chan struct{})
	}
	return a.shutdownDone
}

func (a *App) shutdownError() error {
	a.shutdownMu.Lock()
	defer a.shutdownMu.Unlock()
	return a.shutdownErr
}

func (a *App) moduleStopTimeout() time.Duration {
	timeout := a.cfg.JobsDefaultTimeout + 5*time.Second
	if timeout < 10*time.Second {
		return 10 * time.Second
	}
	if timeout > 65*time.Second {
		return 65 * time.Second
	}
	return timeout
}

// activationListeners mencoba mendapatkan listener dari systemd socket activation.
func activationListeners() ([]net.Listener, error) {
	return nil, nil
}
