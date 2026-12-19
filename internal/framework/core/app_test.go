// Package framework — tes lifecycle dan shutdown server.
package framework

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func TestFrameworkHealthAndStaticRoutes(t *testing.T) {
	app, err := New(Config{DatabaseURL: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	health := httptest.NewRecorder()
	app.Mux().ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/health", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", health.Code, http.StatusOK)
	}
	if got := health.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("GET /health Cache-Control = %q, want no-store", got)
	}
	var response healthResponse
	if err := json.Unmarshal(health.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if response.Status != "ok" {
		t.Errorf("health status = %q, want ok", response.Status)
	}
	if check := response.Checks["control_database"]; check.Status != "ok" || check.LatencyMS < 0 {
		t.Errorf("control database health = %+v, want successful check with non-negative latency", check)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(health.Body.Bytes(), &fields); err != nil {
		t.Fatalf("decode health fields: %v", err)
	}
	for _, redundant := range []string{"service", "version", "started_at", "uptime_seconds", "metrics_path"} {
		if _, ok := fields[redundant]; ok {
			t.Errorf("health response includes capacity metadata %q", redundant)
		}
	}

	static := httptest.NewRecorder()
	staticReq := httptest.NewRequest(http.MethodGet, "/static/unknown.css", nil)
	_, pattern := app.Mux().Handler(staticReq)
	if pattern != "GET /static/" {
		t.Fatalf("static route pattern = %q, want GET /static/", pattern)
	}
	app.Mux().ServeHTTP(static, staticReq)
}

func TestFrameworkHealthReportsDatabaseFailure(t *testing.T) {
	app, err := New(Config{DatabaseURL: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })
	if err := app.DB().Close(); err != nil {
		t.Fatalf("close control database: %v", err)
	}

	recorder := httptest.NewRecorder()
	app.Mux().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /health status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
	var response healthResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if response.Status != "degraded" || response.Checks["control_database"].Status != "error" {
		t.Errorf("health response does not report database failure: %+v", response)
	}
}

func TestHybridAdmissionFullForPoolAndTenantHandles(t *testing.T) {
	app, err := New(Config{
		DatabaseURL:           ":memory:",
		ControlDBMaxOpenConns: 1,
		ControlDBMaxIdleConns: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	tx, err := app.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if !app.AdmissionFull() {
		_ = tx.Rollback()
		t.Fatal("pool exhausted by an active transaction was not classified full")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
}

func TestHybridAdmissionFullForExhaustedTenantHandles(t *testing.T) {
	t.Setenv("TENANT_MAX_HANDLES", "1")
	app, err := New(Config{DatabaseURL: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	handle, err := app.TenantDatabases().Open("capacity-test")
	if err != nil {
		t.Fatal(err)
	}
	defer handle.Release()
	if !app.AdmissionFull() {
		t.Fatal("exhausted tenant handle limit was not classified full")
	}
}

func TestHybridAdmissionAllowsNewTenantWhenHandleCanBeEvicted(t *testing.T) {
	t.Setenv("TENANT_MAX_HANDLES", "1")
	app, err := New(Config{
		DatabaseURL:                    ":memory:",
		CapacityCPUThresholdPercent:    100,
		CapacityMemoryThresholdPercent: 100,
		CapacityDiskThresholdPercent:   100,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	idleHandle, err := app.TenantDatabases().Open("idle-tenant")
	if err != nil {
		t.Fatal(err)
	}
	idleHandle.Release()

	if got := app.tenants.capacitySnapshot().idleHandles; got != 1 {
		t.Fatalf("idle tenant handles = %d, want 1", got)
	}
	if app.AdmissionFull() {
		t.Fatal("idle tenant handle caused a false capacity refusal")
	}
	newHandle, err := app.TenantDatabases().Open("new-tenant")
	if err != nil {
		t.Fatalf("resolver refused a new tenant despite an idle handle: %v", err)
	}
	newHandle.Release()
}

func TestAdmissionCPUUsesInitialAndPeriodicSamples(t *testing.T) {
	app, err := New(Config{DatabaseURL: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	app.admissionMu.Lock()
	initialTotal := app.admissionCPUTotal
	app.admissionMu.Unlock()
	if initialTotal == 0 {
		t.Fatal("New did not take an initial CPU sample")
	}

	sampled := &App{cfg: Config{CapacityCPUThresholdPercent: 75}}
	sampled.recordCPUSample(100, 1000)
	if sampled.cpuAtThreshold() {
		t.Fatal("initial CPU sample was incorrectly treated as a full interval")
	}
	sampled.recordCPUSample(120, 1100)
	if !sampled.cpuAtThreshold() {
		t.Fatal("high CPU usage in the next sample was not classified full")
	}
	sampled.recordCPUSample(150, 1200)
	if sampled.cpuAtThreshold() {
		t.Fatal("below-threshold CPU usage remained classified full")
	}
}

func TestDiskThresholdUsesCurrentDirectoryForRelativeDatabaseURL(t *testing.T) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(".", &stat); err != nil {
		t.Fatalf("stat current directory: %v", err)
	}
	if stat.Blocks == 0 {
		t.Skip("filesystem reports no blocks")
	}
	usedPercent := int((stat.Blocks - stat.Bfree) * 100 / stat.Blocks)
	if usedPercent == 0 {
		t.Skip("current filesystem has no measurable used percentage")
	}

	app := &App{cfg: Config{
		DatabaseURL:                  "app.db",
		CapacityDiskThresholdPercent: usedPercent,
	}}
	if !app.diskAtThreshold() {
		t.Fatalf("relative database path did not classify current filesystem usage at %d%%", usedPercent)
	}
}

func TestCapacityEndpointRequiresSessionAndReportsResourceMetrics(t *testing.T) {
	app, err := New(Config{DatabaseURL: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(t.Context()) })

	unauthorized := httptest.NewRecorder()
	app.Mux().ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/health/capacity", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated GET /health/capacity status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}

	previousResolveCurrentUser := ResolveCurrentUser
	ResolveCurrentUser = func(*http.Request) (string, bool, error) {
		return "test-user", true, nil
	}
	t.Cleanup(func() { ResolveCurrentUser = previousResolveCurrentUser })

	recorder := httptest.NewRecorder()
	app.Mux().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health/capacity", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("authenticated GET /health/capacity status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("GET /health/capacity Cache-Control = %q, want no-store", got)
	}

	var response capacityResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode capacity response: %v", err)
	}
	if response.Service != "gatraframework" || response.Version == "" || response.CapturedAt == "" {
		t.Errorf("capacity response lacks service metadata: %+v", response)
	}
	if response.Process.Goroutines < 1 || response.Process.MaxProcs < 1 || response.Process.AvailableCPUs < 1 {
		t.Errorf("invalid process capacity metrics: %+v", response.Process)
	}
	if response.DatabasePool.MaxOpenConnections < 1 ||
		response.DatabasePool.OpenConnections < response.DatabasePool.InUseConnections ||
		response.DatabasePool.AvailableConnections == nil {
		t.Errorf("invalid database pool capacity metrics: %+v", response.DatabasePool)
	}
	if response.TenantDBHandles.MaxHandles < 1 ||
		response.TenantDBHandles.AvailableHandles < 0 ||
		response.TenantDBHandles.AvailableHandles > response.TenantDBHandles.MaxHandles {
		t.Errorf("invalid tenant handle capacity metrics: %+v", response.TenantDBHandles)
	}
	if response.Process.CPUThresholdPct < 1 || response.Process.CPUThresholdPct > 100 ||
		response.Process.MemoryThresholdPct < 1 || response.Process.MemoryThresholdPct > 100 ||
		response.DatabasePool.DiskThresholdPct < 1 || response.DatabasePool.DiskThresholdPct > 100 {
		t.Errorf("capacity thresholds are not active: cpu=%d memory=%d disk=%d",
			response.Process.CPUThresholdPct,
			response.Process.MemoryThresholdPct,
			response.DatabasePool.DiskThresholdPct)
	}
}

func TestUserNamespaceDoesNotRedirectSingleSegmentPaths(t *testing.T) {
	app := &App{
		mux:     http.NewServeMux(),
		userMux: http.NewServeMux(),
	}
	app.mux.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	app.RegisterUserMount(Group{
		Routes: []Route{{
			Method:  http.MethodGet,
			Path:    "/alice/app",
			Handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
		}},
	})
	app.mountUserNamespace()

	for _, path := range []struct {
		path       string
		statusCode int
	}{
		{path: "/robots.txt", statusCode: http.StatusNoContent},
		{path: "/unknown", statusCode: http.StatusNotFound},
	} {
		req := httptest.NewRequest(http.MethodGet, path.path, nil)
		recorder := httptest.NewRecorder()
		app.mux.ServeHTTP(recorder, req)
		if recorder.Code != path.statusCode {
			t.Errorf("GET %s status = %d, want %d", path.path, recorder.Code, path.statusCode)
		}
		if location := recorder.Header().Get("Location"); location != "" {
			t.Errorf("GET %s unexpectedly redirected to %q", path.path, location)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/alice/app", nil)
	recorder := httptest.NewRecorder()
	app.mux.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("GET /alice/app status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

type failingStopModule struct {
	name string
}

func (m *failingStopModule) Name() string                { return m.name }
func (m *failingStopModule) Register(*App) error         { return nil }
func (m *failingStopModule) Start(context.Context) error { return nil }
func (m *failingStopModule) Stop(context.Context) error  { return errors.New("worker belum berhenti") }

func TestShutdownDoesNotCloseDBWhenStopFails(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}

	app := &App{
		cfg:          Config{JobsDefaultTimeout: time.Millisecond},
		db:           db,
		server:       &http.Server{},
		shutdownDone: make(chan struct{}),
	}

	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
		_ = db.Close()
	})

	RegisterModuleInstance(&failingStopModule{name: "slow-worker"})
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := app.beginShutdown(context.Background()); err == nil {
		t.Fatal("beginShutdown harus melaporkan kegagalan stop")
	}
	db.mu.Lock()
	closed := db.closed
	db.mu.Unlock()
	if closed {
		t.Fatal("database tidak boleh ditutup saat StopModules gagal")
	}
}

type startupTrackingModule struct {
	name     string
	started  bool
	stopped  bool
	startErr error
	stopErr  error
}

func (m *startupTrackingModule) Name() string                { return m.name }
func (m *startupTrackingModule) Register(*App) error         { return nil }
func (m *startupTrackingModule) Start(context.Context) error { m.started = true; return m.startErr }
func (m *startupTrackingModule) Stop(context.Context) error  { m.stopped = true; return m.stopErr }

type contextTrackingStopModule struct {
	name         string
	stopCtxErr   error
	stopped      bool
	stopDeadline time.Time
}

func (m *contextTrackingStopModule) Name() string                { return m.name }
func (m *contextTrackingStopModule) Register(*App) error         { return nil }
func (m *contextTrackingStopModule) Start(context.Context) error { return nil }
func (m *contextTrackingStopModule) Stop(ctx context.Context) error {
	m.stopped = true
	m.stopCtxErr = ctx.Err()
	m.stopDeadline, _ = ctx.Deadline()
	select {
	case <-time.After(20 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestStartListenFailureStopsModulesAndClosesDB(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = occupied.Close() }()
	_, portText, err := net.SplitHostPort(occupied.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}

	db, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	app := &App{
		cfg:          Config{Port: strconv.Itoa(port), JobsDefaultTimeout: time.Millisecond},
		db:           db,
		mux:          http.NewServeMux(),
		shutdownDone: make(chan struct{}),
	}
	app.server = &http.Server{Addr: ":" + app.cfg.Port, Handler: app.mux}

	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	tracker := &startupTrackingModule{name: "startup-tracker"}
	RegisterModuleInstance(tracker)
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := app.Start(); err == nil {
		t.Fatal("Start harus gagal ketika port sudah dipakai")
	}
	if !tracker.started || !tracker.stopped {
		t.Fatalf("module lifecycle started=%v stopped=%v", tracker.started, tracker.stopped)
	}
	db.mu.Lock()
	closed := db.closed
	db.mu.Unlock()
	if !closed {
		t.Fatal("database harus ditutup setelah listener gagal")
	}
}

func TestShutdownUsesSeparateModuleBudget(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	tracker := &contextTrackingStopModule{name: "slow-stop"}
	RegisterModuleInstance(tracker)
	db, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	app := &App{
		cfg:          Config{JobsDefaultTimeout: time.Second},
		db:           db,
		server:       &http.Server{},
		shutdownDone: make(chan struct{}),
	}
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatal(err)
	}

	serverCtx, serverCancel := context.WithCancel(context.Background())
	serverCancel()
	if err := app.beginShutdownWithTimeout(serverCtx, context.Background(), time.Second); err != nil {
		t.Fatalf("beginShutdownWithTimeout: %v", err)
	}
	if !tracker.stopped {
		t.Fatal("Stop harus dipanggil meski server drain context sudah dibatalkan")
	}
	if tracker.stopCtxErr != nil {
		t.Fatalf("Stop context already canceled: %v", tracker.stopCtxErr)
	}
}

func TestServeWaitsForSingleShutdownCleanup(t *testing.T) {
	requestStarted := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		close(requestStarted)
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	app := &App{
		mux:          mux,
		server:       &http.Server{Handler: mux},
		shutdownDone: make(chan struct{}),
		cfg:          Config{JobsDefaultTimeout: time.Second},
	}
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})
	tracker := &contextTrackingStopModule{name: "drain-budget"}
	RegisterModuleInstance(tracker)
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	serveDone := make(chan error, 1)
	go func() {
		err := app.server.Serve(ln)
		if err == http.ErrServerClosed {
			<-app.shutdownDoneChannel()
			serveDone <- nil
			return
		}
		serveDone <- err
	}()

	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/slow")
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	<-requestStarted

	serverCtx, serverCancel := context.WithTimeout(context.Background(), time.Second)
	defer serverCancel()
	if err := app.beginShutdownWithTimeout(serverCtx, context.Background(), time.Second); err != nil {
		t.Fatalf("beginShutdownWithTimeout: %v", err)
	}
	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("Serve: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Serve tidak menunggu cleanup shutdown")
	}
	if tracker.stopDeadline.IsZero() {
		t.Fatal("Stop tidak menerima deadline modul")
	}
	remaining := time.Until(tracker.stopDeadline)
	if remaining < 700*time.Millisecond {
		t.Fatalf("budget Stop turun terlalu jauh setelah drain: sisa=%v", remaining)
	}
}

func TestStartSIGTERMStopsSlowRequestAndModule(t *testing.T) {
	reservation, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, portText, err := net.SplitHostPort(reservation.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	if err := reservation.Close(); err != nil {
		t.Fatal(err)
	}

	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	tracker := &contextTrackingStopModule{name: "sigterm-stop"}
	RegisterModuleInstance(tracker)
	db, err := Open(filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	requestStarted := make(chan struct{})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		close(requestStarted)
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	app := &App{
		cfg:          Config{Port: portText, JobsDefaultTimeout: time.Second},
		db:           db,
		mux:          mux,
		shutdownDone: make(chan struct{}),
	}
	app.server = &http.Server{Addr: ":" + portText, Handler: mux}
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatal(err)
	}

	startDone := make(chan error, 1)
	go func() { startDone <- app.Start() }()
	select {
	case err := <-startDone:
		t.Fatalf("Start selesai sebelum SIGTERM: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	responseDone := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://127.0.0.1:" + portText + "/slow")
		if err == nil {
			_ = resp.Body.Close()
		}
		responseDone <- err
	}()
	select {
	case <-requestStarted:
	case <-time.After(time.Second):
		t.Fatal("request lambat tidak mulai")
	}

	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-startDone:
		if err != nil {
			t.Fatalf("Start setelah SIGTERM: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Start tidak selesai setelah SIGTERM")
	}
	select {
	case err := <-responseDone:
		if err != nil {
			t.Fatalf("response saat shutdown: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("request lambat tidak selesai saat drain")
	}
	if !tracker.stopped {
		t.Fatal("Stop modul tidak dipanggil saat SIGTERM")
	}
}
