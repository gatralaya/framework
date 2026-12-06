// Package framework menyediakan inti aplikasi Gatra: komposisi modul, router, dan server.
package framework

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// ModuleFunc adalah fungsi pendaftaran satu modul (migrasi + rute).
type ModuleFunc func(*App)

// ModuleState menunjukkan fase lifecycle modul.
type ModuleState string

const (
	StateRegistered ModuleState = "registered"
	StateDisabled   ModuleState = "disabled"
	StateStarted    ModuleState = "started"
	StateStopped    ModuleState = "stopped"
	StateFailed     ModuleState = "failed"
)

// Module adalah kontrak modul baru yang kompatibel dengan ModuleFunc.
type Module interface {
	Name() string
	Register(*App) error
}

// Starter menghidupkan resource hanya saat modul enabled.
type Starter interface {
	Start(context.Context) error
}

// Stopper menghentikan resource modul secara idempotent.
type Stopper interface {
	Stop(context.Context) error
}

// HealthReporter melaporkan kesehatan modul.
type HealthReporter interface {
	Health(context.Context) error
}

// ModuleStatus menyimpan metadata lifecycle modul.
type ModuleStatus struct {
	Name      string
	State     ModuleState
	LastError string
	StartedAt time.Time
	StoppedAt time.Time
}

type moduleRegistration struct {
	name    string
	fn      ModuleFunc
	module  Module
	starter Starter
	stopper Stopper
	health  HealthReporter
	status  ModuleStatus
}

// modules menyimpan modul sesuai urutan pendaftaran (urutan init package).
// Urutan ini menentukan prioritas rute.
var (
	modulesMu     sync.RWMutex
	modules       []moduleRegistration
	legacyCounter uint64
)

// RegisterModule mendaftarkan modul agar dipasang oleh MountModules.
// Dipanggil dari init() tiap modul sehingga main.go cukup blank import.
func RegisterModule(fn ModuleFunc) {
	modulesMu.Lock()
	defer modulesMu.Unlock()
	for {
		legacyCounter++
		name := fmt.Sprintf("legacy-%d", legacyCounter)
		if !moduleNameInUseLocked(name) {
			modules = append(modules, moduleRegistration{
				name: name,
				fn:   fn,
				status: ModuleStatus{
					Name:  name,
					State: StateRegistered,
				},
			})
			return
		}
	}
}

// RegisterModuleNamed mendaftarkan modul legacy dengan nama lifecycle yang jelas.
func RegisterModuleNamed(name string, fn ModuleFunc) {
	modulesMu.Lock()
	defer modulesMu.Unlock()
	if name == "" {
		panic("register module named: nama kosong")
	}
	if moduleNameInUseLocked(name) {
		panic(fmt.Sprintf("register module named: nama duplikat %q", name))
	}
	modules = append(modules, moduleRegistration{
		name: name,
		fn:   fn,
		status: ModuleStatus{
			Name:  name,
			State: StateRegistered,
		},
	})
}

// RegisterModuleInstance mendaftarkan modul yang mengimplement kontrak lifecycle.
func RegisterModuleInstance(module Module) {
	if module == nil {
		return
	}
	name := module.Name()
	if name == "" {
		panic("register module instance: nama kosong")
	}
	registration := moduleRegistration{
		name:   name,
		module: module,
		status: ModuleStatus{
			Name:  name,
			State: StateRegistered,
		},
	}
	if starter, ok := module.(Starter); ok {
		registration.starter = starter
	}
	if stopper, ok := module.(Stopper); ok {
		registration.stopper = stopper
	}
	if health, ok := module.(HealthReporter); ok {
		registration.health = health
	}
	modulesMu.Lock()
	defer modulesMu.Unlock()
	if moduleNameInUseLocked(name) {
		panic(fmt.Sprintf("register module instance: nama duplikat %q", name))
	}
	modules = append(modules, registration)
}

func moduleNameInUseLocked(name string) bool {
	for i := range modules {
		if modules[i].name == name {
			return true
		}
	}
	return false
}

// MountModules memasang semua modul terdaftar ke aplikasi.
func (a *App) MountModules() {
	modulesMu.RLock()
	registrations := append([]moduleRegistration(nil), modules...)
	modulesMu.RUnlock()
	for i := range registrations {
		reg := &registrations[i]
		if reg.module != nil {
			if err := reg.module.Register(a); err != nil {
				panic(fmt.Sprintf("mount module %s: %v", reg.name, err))
			}
		} else if reg.fn != nil {
			reg.fn(a)
		}
	}
}

// SetModuleState mengubah state modul yang terdaftar setelah Register/Start.
func SetModuleState(name string, state ModuleState, err error) {
	setModuleState(name, state, err, "")
}

// SetModuleStateWithReason mengubah state modul dan menyertakan alasan dalam log transisi.
func SetModuleStateWithReason(name string, state ModuleState, err error, reason string) {
	setModuleState(name, state, err, reason)
}

func setModuleState(name string, state ModuleState, err error, reason string) {
	modulesMu.Lock()
	defer modulesMu.Unlock()
	for i := range modules {
		if modules[i].name == name {
			modules[i].status.State = state
			modules[i].status.LastError = ""
			if err != nil {
				modules[i].status.LastError = err.Error()
			}
			if state == StateStarted {
				modules[i].status.StartedAt = time.Now()
			}
			if state == StateStopped {
				modules[i].status.StoppedAt = time.Now()
			}
			if reason == "" {
				log.Printf("module=%s state=%s", modules[i].name, state)
			} else {
				log.Printf("module=%s state=%s reason=%s", modules[i].name, state, reason)
			}
			return
		}
	}
}

// ModuleStatuses mengembalikan snapshot status lifecycle.
func ModuleStatuses() []ModuleStatus {
	modulesMu.RLock()
	defer modulesMu.RUnlock()
	statuses := make([]ModuleStatus, 0, len(modules))
	for i := range modules {
		statuses = append(statuses, modules[i].status)
	}
	return statuses
}

// StartEnabledModules memulai hanya modul terdaftar yang mengimplement Starter.
func (a *App) StartEnabledModules(ctx context.Context) error {
	modulesMu.RLock()
	registrations := append([]moduleRegistration(nil), modules...)
	modulesMu.RUnlock()

	var startErr error
	for i := range registrations {
		reg := &registrations[i]
		if reg.starter == nil {
			continue
		}
		if err := reg.starter.Start(ctx); err != nil {
			SetModuleState(reg.name, StateFailed, err)
			if startErr == nil {
				startErr = fmt.Errorf("start module %s: %w", reg.name, err)
			}
			continue
		}
		status := ModuleStatuses()
		alreadySet := false
		for j := range status {
			if status[j].Name == reg.name && status[j].State != StateRegistered {
				alreadySet = true
				break
			}
		}
		if !alreadySet {
			SetModuleState(reg.name, StateStarted, nil)
		}
	}
	return startErr
}

// StopModules menghentikan starter secara reverse order dengan context yang sama.
func (a *App) StopModules(ctx context.Context) error {
	modulesMu.RLock()
	registrations := append([]moduleRegistration(nil), modules...)
	modulesMu.RUnlock()

	var stopErr error
	for i := len(registrations) - 1; i >= 0; i-- {
		reg := &registrations[i]
		if reg.stopper == nil {
			continue
		}
		statuses := ModuleStatuses()
		started := false
		for j := range statuses {
			if statuses[j].Name == reg.name &&
				(statuses[j].State == StateStarted || statuses[j].State == StateStopped) {
				started = statuses[j].State == StateStarted
				break
			}
		}
		if !started {
			continue
		}
		if err := reg.stopper.Stop(ctx); err != nil {
			SetModuleState(reg.name, StateFailed, err)
			if stopErr == nil {
				stopErr = fmt.Errorf("stop module %s: %w", reg.name, err)
			}
			continue
		}
		SetModuleState(reg.name, StateStopped, nil)
	}
	return stopErr
}

// MountModuleHealth memasang endpoint internal status lifecycle.
func (a *App) MountModuleHealth() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		statuses := ModuleStatuses()
		modulesMu.RLock()
		healthByName := make(map[string]HealthReporter, len(modules))
		for i := range modules {
			if modules[i].health != nil {
				healthByName[modules[i].name] = modules[i].health
			}
		}
		modulesMu.RUnlock()
		results := make([]map[string]any, 0, len(statuses))
		for i := range statuses {
			entry := map[string]any{
				"name":       statuses[i].Name,
				"state":      statuses[i].State,
				"last_error": statuses[i].LastError,
			}
			if health := healthByName[statuses[i].Name]; health != nil {
				if err := health.Health(r.Context()); err != nil {
					entry["health_error"] = err.Error()
				}
			}
			results = append(results, entry)
		}
		JSON(w, http.StatusOK, map[string]any{"modules": results})
	})
	a.Mux().Handle("GET /internal/health/modules", Private(handler))
}
