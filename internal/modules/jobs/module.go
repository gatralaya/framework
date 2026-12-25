// Package jobs menyediakan job queue SQLite in-process yang lazy.
package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

const maxPayloadBytes = 64 * 1024

// Handler menangani eksekusi satu job.
type Handler func(context.Context, []byte) error

type jobIDKey struct{}

var jobIDContextKey = jobIDKey{}

var (
	handlersMu    sync.RWMutex
	handlers      = map[string]Handler{}
	queue         *Queue
	workerStarted bool
)

// JobIDFromContext mengembalikan id job yang sedang diproses worker.
func JobIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(jobIDContextKey).(string); ok {
		return v
	}
	return ""
}

// SetJobResult menyimpan hasil job (map) ke metadata record job.
// Dipakai handler worker untuk menyimpan data yang dibaca FE setelah done.
func SetJobResult(ctx context.Context, result map[string]any) error {
	jobID := JobIDFromContext(ctx)
	if queue == nil {
		return errors.New("queue jobs belum dipasang")
	}
	if jobID == "" {
		return errors.New("job id tidak ditemukan di context")
	}
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	updateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return queue.store.Update(updateCtx, collectionstore.JobsCollection, jobID, collectionstore.DocumentPatch{
		Metadata: map[string]any{
			"result":     string(data),
			"updated_at": time.Now().UTC(),
		},
	})
}

// WorkerStarted melaporkan apakah worker job sudah berjalan.
func WorkerStarted() bool {
	return workerStarted
}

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

// Get mengambil status job berdasarkan id.
func Get(ctx context.Context, id string) (Job, error) {
	if queue == nil {
		return Job{}, errors.New("queue jobs belum dipasang")
	}
	return queue.Get(ctx, id)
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
	app.RegisterMount(framework.Group{Prefix: "", Routes: []framework.Route{
		{Method: "GET", Path: "/api/jobs/{id}", Handler: jobStatusHandler, Access: framework.AccessPublic},
	}})
	return nil
}

func jobStatusHandler(w http.ResponseWriter, r *http.Request) {
	job, err := Get(r.Context(), r.PathValue("id"))
	if err != nil {
		framework.ErrorJSON(w, http.StatusNotFound, "job not found")
		return
	}
	framework.JSON(w, http.StatusOK, job)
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
	workerStarted = true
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
