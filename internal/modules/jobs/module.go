// Package jobs menyediakan job queue SQLite in-process yang lazy.
package jobs

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/gatralaya/framework/internal/framework/core"
)

const maxPayloadBytes = 64 * 1024

// Handler menangani eksekusi satu job.
type Handler func(context.Context, []byte) error

var (
	handlersMu sync.RWMutex
	handlers   = map[string]Handler{}
	queue      *Queue
)

// RegisterHandler mendaftarkan handler job tanpa membuat goroutine atau koneksi.
func RegisterHandler(name string, handler Handler) {
	handlersMu.Lock()
	defer handlersMu.Unlock()
	handlers[name] = handler
}

// ConfigureQueue menyiapkan queue untuk koneksi SQLite yang diberikan.
func ConfigureQueue(db *sql.DB, cfg framework.Config) {
	queue = NewQueue(db, cfg)
}

// ConfigureRetentionQueue menyiapkan queue sementara untuk retensi job.
func ConfigureRetentionQueue(db *sql.DB, cfg framework.Config) *Queue {
	return NewQueue(db, cfg)
}

// Enqueue memasukkan job memakai queue yang telah dipasang oleh modul jobs.
func Enqueue(ctx context.Context, req EnqueueRequest) (Job, error) {
	if queue == nil {
		if enqueueOutcomeCallback != nil {
			enqueueOutcomeCallback(payloadChannel(req.Payload), "failure")
		}
		return Job{}, errors.New("queue jobs belum dipasang")
	}
	return queue.Enqueue(ctx, req)
}

type module struct {
	app      *framework.App
	queue    *Queue
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	stopOnce sync.Once
	stopDone chan struct{}
}

func init() {
	framework.RegisterModuleInstance(&module{})
}

// Name mengembalikan nama modul.
func (m *module) Name() string { return "jobs" }

// Register memasang migrasi dan route ringan tanpa memulai worker.
func (m *module) Register(app *framework.App) error {
	repo := NewRepository(app.DB().DB)
	if err := repo.RunMigrations(); err != nil {
		return err
	}
	m.app = app
	m.queue = NewQueue(app.DB().DB, app.Config())
	ConfigureQueue(app.DB().DB, app.Config())
	return nil
}

// Start memulai worker hanya jika enabled dan memiliki handler.
func (m *module) Start(ctx context.Context) error {
	cfg := m.app.Config()
	if !cfg.JobsEnabled {
		framework.SetModuleStateWithReason("jobs", framework.StateDisabled, nil, "jobs_disabled")
		return nil
	}
	handlersMu.RLock()
	handlerCount := len(handlers)
	handlersMu.RUnlock()
	if handlerCount == 0 {
		framework.SetModuleStateWithReason("jobs", framework.StateDisabled, nil, "no_handlers")
		return nil
	}
	workerCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	m.cancel = cancel
	m.queue.Start(workerCtx, &m.wg)
	framework.SetModuleState("jobs", framework.StateStarted, nil)
	return nil
}

// Stop menghentikan poller dan menunggu worker selesai.
func (m *module) Stop(ctx context.Context) error {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.stopOnce.Do(func() {
		m.stopDone = make(chan struct{})
		go func() {
			m.wg.Wait()
			close(m.stopDone)
		}()
	})
	select {
	case <-m.stopDone:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Health memeriksa koneksi database.
func (m *module) Health(ctx context.Context) error {
	if m.app == nil {
		return nil
	}
	return m.app.DB().PingContext(ctx)
}
