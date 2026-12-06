// Package framework — tes registry dan lifecycle modul.
package framework

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type lifecycleTestModule struct {
	name      string
	events    *[]string
	startErr  error
	disabled  bool
	healthErr error
}

func (m *lifecycleTestModule) Name() string { return m.name }

func (m *lifecycleTestModule) Register(_ *App) error {
	return nil
}

func (m *lifecycleTestModule) Start(_ context.Context) error {
	*m.events = append(*m.events, m.name+":start")
	if m.startErr != nil {
		return m.startErr
	}
	if m.disabled {
		SetModuleState(m.name, StateDisabled, nil)
	}
	return nil
}

func (m *lifecycleTestModule) Stop(_ context.Context) error {
	*m.events = append(*m.events, m.name+":stop")
	return nil
}

func (m *lifecycleTestModule) Health(_ context.Context) error {
	return m.healthErr
}

func TestModuleLifecycleStartStopAndReverse(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	events := []string{}
	first := &lifecycleTestModule{name: "first", events: &events}
	second := &lifecycleTestModule{name: "second", events: &events}
	RegisterModuleInstance(first)
	RegisterModuleInstance(second)

	app := &App{}
	app.MountModules()
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatalf("StartEnabledModules: %v", err)
	}
	if err := app.StopModules(context.Background()); err != nil {
		t.Fatalf("StopModules: %v", err)
	}
	if err := app.StopModules(context.Background()); err != nil {
		t.Fatalf("second StopModules: %v", err)
	}

	want := []string{"first:start", "second:start", "second:stop", "first:stop"}
	if len(events) != len(want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("events = %v, want %v", events, want)
		}
	}
}

func TestDisabledModuleDoesNotStop(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	events := []string{}
	module := &lifecycleTestModule{name: "disabled", events: &events, disabled: true}
	RegisterModuleInstance(module)

	app := &App{}
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatalf("StartEnabledModules: %v", err)
	}
	if err := app.StopModules(context.Background()); err != nil {
		t.Fatalf("StopModules: %v", err)
	}
	statuses := ModuleStatuses()
	if len(statuses) != 1 || statuses[0].State != StateDisabled {
		t.Fatalf("statuses = %v, want disabled", statuses)
	}
	if len(events) != 1 || events[0] != "disabled:start" {
		t.Fatalf("events = %v, disabled module must not stop", events)
	}
}

func TestModuleStartFailureIsRecorded(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	events := []string{}
	wantErr := errors.New("start gagal")
	RegisterModuleInstance(&lifecycleTestModule{
		name:     "broken",
		events:   &events,
		startErr: wantErr,
	})

	app := &App{}
	err := app.StartEnabledModules(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("StartEnabledModules err = %v, want %v", err, wantErr)
	}
	statuses := ModuleStatuses()
	if len(statuses) != 1 || statuses[0].State != StateFailed {
		t.Fatalf("statuses = %v, want failed", statuses)
	}
}

func TestNamedRegistrationAndPrivateModuleHealth(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	RegisterModuleNamed("named", func(*App) {})
	app := &App{mux: http.NewServeMux()}
	app.MountModuleHealth()

	req := httptest.NewRequest(http.MethodGet, "/internal/health/modules", nil)
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("health status = %d, want unauthorized", rec.Code)
	}
}

func TestModuleHealthSuccessIncludesStatus(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
		CurrentUser = func(*http.Request) (string, bool) { return "", false }
	})

	RegisterModuleNamed("index", func(*App) {})
	SetModuleState("index", StateStarted, nil)
	oldCurrentUser := CurrentUser
	CurrentUser = func(*http.Request) (string, bool) { return "user-1", true }
	t.Cleanup(func() { CurrentUser = oldCurrentUser })

	app := &App{mux: http.NewServeMux()}
	app.MountModuleHealth()
	req := httptest.NewRequest(http.MethodGet, "/internal/health/modules", nil)
	rec := httptest.NewRecorder()
	app.Mux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); !strings.Contains(got, `"name":"index"`) || !strings.Contains(got, `"state":"started"`) {
		t.Fatalf("health body = %s", got)
	}
}

func TestSetModuleStateWithReasonLogsSingleTransition(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	RegisterModuleNamed("reasoned", func(*App) {})
	var output strings.Builder
	oldWriter := log.Writer()
	oldFlags := log.Flags()
	log.SetOutput(&output)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	})

	SetModuleStateWithReason("reasoned", StateDisabled, nil, "no_handlers")

	want := "module=reasoned state=disabled reason=no_handlers\n"
	if got := output.String(); got != want {
		t.Fatalf("state transition log = %q, want %q", got, want)
	}
	statuses := ModuleStatuses()
	if len(statuses) != 1 || statuses[0].State != StateDisabled {
		t.Fatalf("statuses = %v, want one disabled module", statuses)
	}
}

func TestShutdownRunsCleanupOnce(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	events := []string{}
	RegisterModuleInstance(&lifecycleTestModule{name: "shutdown", events: &events})
	app := &App{
		server:       &http.Server{},
		shutdownDone: make(chan struct{}),
	}
	if err := app.StartEnabledModules(context.Background()); err != nil {
		t.Fatalf("StartEnabledModules: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := app.beginShutdown(context.Background()); err != nil {
				t.Errorf("beginShutdown: %v", err)
			}
		}()
	}
	wg.Wait()

	if len(events) != 2 || events[0] != "shutdown:start" || events[1] != "shutdown:stop" {
		t.Fatalf("events = %v, want start then single stop", events)
	}
}

func TestLegacyRegistrationsUseUniqueNames(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	RegisterModule(func(*App) {})
	RegisterModule(func(*App) {})
	modulesMu.RLock()
	defer modulesMu.RUnlock()
	if len(modules) != 2 {
		t.Fatalf("module count = %d, want 2", len(modules))
	}
	if modules[0].name == modules[1].name {
		t.Fatalf("legacy names duplicate: %q", modules[0].name)
	}
	for i := range modules {
		if modules[i].status.Name != modules[i].name {
			t.Fatalf("status name = %q, want %q", modules[i].status.Name, modules[i].name)
		}
	}
}

func TestNamedRegistrationsRejectDuplicateNames(t *testing.T) {
	modulesMu.Lock()
	saved := append([]moduleRegistration(nil), modules...)
	modules = nil
	modulesMu.Unlock()
	t.Cleanup(func() {
		modulesMu.Lock()
		modules = saved
		modulesMu.Unlock()
	})

	RegisterModuleNamed("duplicate", func(*App) {})
	defer func() {
		if recover() == nil {
			t.Fatal("RegisterModuleNamed harus panic untuk nama duplikat")
		}
	}()
	RegisterModuleNamed("duplicate", func(*App) {})
}
