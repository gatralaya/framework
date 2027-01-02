// Package framework adalah seluruh inti framework Gatra: konfigurasi, database SQLite,
// router, middleware, SSR + i18n, live reload development, komposisi modul, dan server.
package framework

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	startedAt    time.Time
	mux          *http.ServeMux
	userMux      *http.ServeMux
	server       *http.Server
	shutdownOnce sync.Once
	shutdownMu   sync.Mutex
	shutdownDone chan struct{}
	shutdownErr  error
	metricsStop  context.CancelFunc

	admissionMu       sync.Mutex
	admissionCPUIdle  uint64
	admissionCPUTotal uint64
	admissionCPUFull  bool
}

// New membuat aplikasi baru dari konfigurasi.
func New(cfg Config) (*App, error) {
	db, err := OpenWithConfig(cfg.DatabaseURL, cfg)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}

	a := &App{
		cfg:          cfg,
		db:           db,
		tenants:      NewTenantDatabaseResolver(cfg.DatabaseURL, cfg.UserDatabaseDir),
		startedAt:    time.Now().UTC(),
		mux:          http.NewServeMux(),
		userMux:      http.NewServeMux(),
		shutdownDone: make(chan struct{}),
	}

	a.mountUserNamespace()

	// Route operasional dan aset bersama dimiliki framework, bukan modul fitur.
	a.mux.HandleFunc("GET /health", a.health)
	a.mux.Handle("GET /health/capacity", wrap(a.capacity, AccessPrivate))
	a.mux.Handle("GET /static/", noCache(http.StripPrefix("/static/", http.FileServer(http.Dir("static")))))

	// Metrik internal dipakai untuk memantau control DB, tenant, resolver, dan
	// disk tanpa menambah koneksi atau pekerjaan pada jalur request.
	a.mux.Handle("GET /internal/metrics", Private(metrics.Handler()))
	metricsCtx, metricsCancel := context.WithCancel(context.Background())
	a.metricsStop = metricsCancel
	go a.sampleFileSizes(metricsCtx)
	a.sampleCPU()
	go a.sampleAdmissionCPU(metricsCtx)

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

type healthCheck struct {
	Status    string  `json:"status"`
	LatencyMS float64 `json:"latency_ms"`
}

type healthResponse struct {
	Status string                 `json:"status"`
	Checks map[string]healthCheck `json:"checks"`
}

type processCapacity struct {
	Goroutines         int    `json:"goroutines"`
	MaxProcs           int    `json:"max_procs"`
	AvailableCPUs      int    `json:"available_cpus"`
	CPUThresholdPct    int    `json:"cpu_threshold_percent"`
	HeapAllocBytes     uint64 `json:"heap_alloc_bytes"`
	HeapSysBytes       uint64 `json:"heap_sys_bytes"`
	StackInuseBytes    uint64 `json:"stack_inuse_bytes"`
	MemoryThresholdPct int    `json:"memory_threshold_percent"`
	GCCycles           uint32 `json:"gc_cycles"`
}

type databasePoolCapacity struct {
	OpenConnections      int     `json:"open_connections"`
	InUseConnections     int     `json:"in_use_connections"`
	IdleConnections      int     `json:"idle_connections"`
	MaxOpenConnections   int     `json:"max_open_connections"`
	AvailableConnections *int    `json:"available_connections"`
	WaitCount            int64   `json:"wait_count"`
	WaitDurationMS       float64 `json:"wait_duration_ms"`
	DiskThresholdPct     int     `json:"disk_threshold_percent"`
}

type tenantHandleCapacity struct {
	OpenHandles      int `json:"open_handles"`
	IdleHandles      int `json:"idle_handles"`
	OpeningHandles   int `json:"opening_handles"`
	MaxHandles       int `json:"max_handles"`
	AvailableHandles int `json:"available_handles"`
}

type capacityResponse struct {
	Service         string               `json:"service"`
	Version         string               `json:"version"`
	CapturedAt      string               `json:"captured_at"`
	UptimeSeconds   float64              `json:"uptime_seconds"`
	Process         processCapacity      `json:"process"`
	DatabasePool    databasePoolCapacity `json:"database_pool"`
	TenantDBHandles tenantHandleCapacity `json:"tenant_database_handles"`
	Modules         map[string]any       `json:"modules,omitempty"`
}

// CapacityProvider lets a module expose its own runtime counters in
// GET /health/capacity without the core package importing the module.
type CapacityProvider func() any

var (
	capacityProviders   = map[string]CapacityProvider{}
	capacityProvidersMu sync.RWMutex
)

// RegisterCapacityProvider adds a module-level capacity snapshot provider.
func RegisterCapacityProvider(name string, provider CapacityProvider) {
	capacityProvidersMu.Lock()
	defer capacityProvidersMu.Unlock()
	capacityProviders[name] = provider
}

func (a *App) health(w http.ResponseWriter, r *http.Request) {
	const databaseTimeout = 2 * time.Second
	ctx, cancel := context.WithTimeout(r.Context(), databaseTimeout)
	defer cancel()

	pingStarted := time.Now()
	pingErr := a.db.PingContext(ctx)
	databaseStatus := "ok"
	status := "ok"
	httpStatus := http.StatusOK
	if pingErr != nil {
		databaseStatus = "error"
		status = "degraded"
		httpStatus = http.StatusServiceUnavailable
		log.Printf("health check control database failed: %v", pingErr)
	}

	response := healthResponse{
		Status: status,
		Checks: map[string]healthCheck{
			"control_database": {
				Status:    databaseStatus,
				LatencyMS: float64(time.Since(pingStarted).Microseconds()) / 1000,
			},
		},
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write health response: %v", err)
	}
}

func (a *App) capacity(w http.ResponseWriter, _ *http.Request) {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)

	dbStats := a.db.Stats()
	tenantStats := a.tenants.capacitySnapshot()
	cpuThreshold := capacityThresholdPercent(a.cfg.CapacityCPUThresholdPercent, 80)
	memoryThreshold := capacityThresholdPercent(a.cfg.CapacityMemoryThresholdPercent, 80)
	diskThreshold := capacityThresholdPercent(a.cfg.CapacityDiskThresholdPercent, 80)
	capturedAt := time.Now().UTC()
	response := capacityResponse{
		Service:       "gatraframework",
		Version:       appVersion,
		CapturedAt:    capturedAt.Format(time.RFC3339),
		UptimeSeconds: time.Since(a.startedAt).Seconds(),
		Process: processCapacity{
			Goroutines:         runtime.NumGoroutine(),
			MaxProcs:           runtime.GOMAXPROCS(0),
			AvailableCPUs:      runtime.NumCPU(),
			CPUThresholdPct:    cpuThreshold,
			HeapAllocBytes:     memory.HeapAlloc,
			HeapSysBytes:       memory.HeapSys,
			StackInuseBytes:    memory.StackInuse,
			MemoryThresholdPct: memoryThreshold,
			GCCycles:           memory.NumGC,
		},
		DatabasePool: databasePoolCapacity{
			OpenConnections:      dbStats.OpenConnections,
			InUseConnections:     dbStats.InUse,
			IdleConnections:      dbStats.Idle,
			MaxOpenConnections:   dbStats.MaxOpenConnections,
			AvailableConnections: availablePoolConnections(dbStats.MaxOpenConnections, dbStats.InUse),
			WaitCount:            dbStats.WaitCount,
			WaitDurationMS:       float64(dbStats.WaitDuration.Microseconds()) / 1000,
			DiskThresholdPct:     diskThreshold,
		},
		TenantDBHandles: tenantHandleCapacity{
			OpenHandles:      tenantStats.openHandles,
			IdleHandles:      tenantStats.idleHandles,
			OpeningHandles:   tenantStats.openingHandles,
			MaxHandles:       tenantStats.maxHandles,
			AvailableHandles: max(0, tenantStats.maxHandles-tenantStats.openHandles-tenantStats.openingHandles),
		},
	}

	capacityProvidersMu.RLock()
	providers := make(map[string]CapacityProvider, len(capacityProviders))
	for name, provider := range capacityProviders {
		providers[name] = provider
	}
	capacityProvidersMu.RUnlock()
	modules := make(map[string]any, len(providers))
	for name, provider := range providers {
		modules[name] = provider()
	}
	response.Modules = modules

	w.Header().Set("Cache-Control", "no-store")
	JSON(w, http.StatusOK, response)
}

func availablePoolConnections(maxOpen, inUse int) *int {
	if maxOpen <= 0 {
		return nil
	}
	available := max(0, maxOpen-inUse)
	return &available
}

func capacityThresholdPercent(value, fallback int) int {
	if value < 1 {
		return fallback
	}
	if value > 100 {
		return 100
	}
	return value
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

func (a *App) sampleAdmissionCPU(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.sampleCPU()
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

// AdmissionFull menentukan apakah penerimaan autentikasi baru harus ditolak.
// Keputusan adalah gabungan ambang sumber daya dan batas pool/handle yang nyata.
func (a *App) AdmissionFull() bool {
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)

	if a.cpuAtThreshold() ||
		a.memoryAtThreshold(&memory) ||
		a.diskAtThreshold() {
		return true
	}

	dbStats := a.db.Stats()
	if dbStats.MaxOpenConnections > 0 &&
		dbStats.InUse >= dbStats.MaxOpenConnections {
		return true
	}

	tenantStats := a.tenants.capacitySnapshot()
	if tenantStats.maxHandles > 0 &&
		tenantStats.openHandles+tenantStats.openingHandles >= tenantStats.maxHandles &&
		tenantStats.idleHandles == 0 {
		return true
	}
	return false
}

// IsAdmissionFull adalah nama eksplisit yang dapat dipakai oleh integrator.
func (a *App) IsAdmissionFull() bool {
	return a.AdmissionFull()
}

func (a *App) cpuAtThreshold() bool {
	a.admissionMu.Lock()
	defer a.admissionMu.Unlock()
	return a.admissionCPUFull
}

func (a *App) sampleCPU() {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		a.admissionMu.Lock()
		a.admissionCPUIdle = 0
		a.admissionCPUTotal = 0
		a.admissionCPUFull = false
		a.admissionMu.Unlock()
		return
	}
	var idle, total uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			continue
		}
		for i := 1; i < len(fields); i++ {
			value, err := strconv.ParseUint(fields[i], 10, 64)
			if err != nil {
				continue
			}
			total += value
			if i == 4 {
				idle += value
			}
		}
		break
	}
	if total == 0 {
		a.admissionMu.Lock()
		a.admissionCPUIdle = 0
		a.admissionCPUTotal = 0
		a.admissionCPUFull = false
		a.admissionMu.Unlock()
		return
	}

	a.recordCPUSample(idle, total)
}

func (a *App) recordCPUSample(idle, total uint64) {
	threshold := capacityThresholdPercent(a.cfg.CapacityCPUThresholdPercent, 80)
	a.admissionMu.Lock()
	lastIdle, lastTotal := a.admissionCPUIdle, a.admissionCPUTotal
	a.admissionCPUIdle, a.admissionCPUTotal = idle, total
	a.admissionCPUFull = false
	if lastTotal > 0 && total > lastTotal && idle >= lastIdle {
		deltaIdle := idle - lastIdle
		deltaTotal := total - lastTotal
		usedPercent := int((deltaTotal - deltaIdle) * 100 / deltaTotal)
		a.admissionCPUFull = usedPercent >= threshold
	}
	a.admissionMu.Unlock()
}

func (a *App) memoryAtThreshold(memory *runtime.MemStats) bool {
	threshold := capacityThresholdPercent(a.cfg.CapacityMemoryThresholdPercent, 80)
	data, err := os.ReadFile("/proc/meminfo")
	if err == nil {
		var totalKB, availableKB uint64
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			value, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				continue
			}
			switch fields[0] {
			case "MemTotal:":
				totalKB = value
			case "MemAvailable:":
				availableKB = value
			}
		}
		if totalKB > 0 {
			usedKB := totalKB
			if availableKB < usedKB {
				usedKB -= availableKB
			} else {
				usedKB = 0
			}
			usedPercent := int(usedKB * 100 / totalKB)
			return usedPercent >= threshold
		}
	}
	const baselineMemoryBytes = uint64(1024 * 1024 * 1024)
	usedPercent := int(memory.HeapAlloc * 100 / baselineMemoryBytes)
	return usedPercent >= threshold
}

func (a *App) diskAtThreshold() bool {
	path := strings.TrimSpace(a.cfg.DatabaseURL)
	if path == "" || path == ":memory:" || strings.Contains(path, "mode=memory") {
		return false
	}
	if strings.HasPrefix(path, "file:") {
		path = strings.TrimPrefix(path, "file:")
		if query := strings.IndexByte(path, '?'); query >= 0 {
			path = path[:query]
		}
	}
	if strings.Contains(path, "://") {
		return false
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	dir := filepath.Dir(absolutePath)
	var stat syscall.Statfs_t
	if err := syscall.Statfs(dir, &stat); err == nil {
		blocks := stat.Blocks
		if blocks > 0 {
			free := stat.Bfree
			used := blocks - free
			usedPercent := int(used * 100 / blocks)
			threshold := capacityThresholdPercent(a.cfg.CapacityDiskThresholdPercent, 80)
			return usedPercent >= threshold
		}
	}
	return false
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
