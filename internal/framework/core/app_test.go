// Package framework — tes lifecycle dan shutdown server.
package framework

import (
	"context"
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

	static := httptest.NewRecorder()
	staticReq := httptest.NewRequest(http.MethodGet, "/static/unknown.css", nil)
	_, pattern := app.Mux().Handler(staticReq)
	if pattern != "GET /static/" {
		t.Fatalf("static route pattern = %q, want GET /static/", pattern)
	}
	app.Mux().ServeHTTP(static, staticReq)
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
