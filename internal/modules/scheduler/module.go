// Package scheduler menyediakan penjadwalan interval yang lazy dan hanya enqueue job.
package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"hash/fnv"
	"log"
	"sync"
	"time"

	"github.com/gatralaya/framework/internal/framework"
	"github.com/gatralaya/framework/internal/modules/jobs"
)

// Schedule mendefinisikan interval penjadwalan.
type Schedule struct {
	Name    string
	Every   time.Duration
	JobName string
	Payload func() []byte
	Enabled func() bool
}

var (
	schedulesMu sync.RWMutex
	schedules   = map[string]Schedule{}
)

// RegisterSchedule mendaftarkan schedule tanpa membuat ticker.
func RegisterSchedule(schedule Schedule) {
	schedulesMu.Lock()
	defer schedulesMu.Unlock()
	schedules[schedule.Name] = schedule
}

type module struct {
	app      *framework.App
	db       *sql.DB
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	stopOnce sync.Once
	stopDone chan struct{}
}

func init() {
	framework.RegisterModuleInstance(&module{})
}

// Name mengembalikan nama modul.
func (m *module) Name() string { return "scheduler" }

// Register menjalankan migrasi ringan tanpa memulai ticker.
func (m *module) Register(app *framework.App) error {
	m.app = app
	m.db = app.DB().DB
	if _, err := m.db.Exec(Migrations); err != nil {
		return err
	}
	return nil
}

// Start memulai ticker hanya saat enabled dan memiliki schedule.
func (m *module) Start(ctx context.Context) error {
	cfg := m.app.Config()
	if !cfg.SchedulerEnabled {
		framework.SetModuleStateWithReason("scheduler", framework.StateDisabled, nil, "scheduler_disabled")
		return nil
	}
	if !cfg.JobsEnabled {
		framework.SetModuleStateWithReason("scheduler", framework.StateDisabled, nil, "jobs_disabled")
		return nil
	}
	if !jobsModuleStarted() {
		framework.SetModuleStateWithReason("scheduler", framework.StateDisabled, nil, "jobs_not_started")
		return nil
	}
	schedulesMu.RLock()
	count := len(schedules)
	schedulesMu.RUnlock()
	if count == 0 {
		framework.SetModuleStateWithReason("scheduler", framework.StateDisabled, nil, "no_schedules")
		return nil
	}

	workerCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	m.cancel = cancel
	workerCount := cfg.SchedulerMaxWorkers
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > 2 {
		workerCount = 2
	}
	for worker := 0; worker < workerCount; worker++ {
		m.wg.Add(1)
		go func(workerID int) {
			defer m.wg.Done()
			ticker := time.NewTicker(cfg.SchedulerPollInterval)
			defer ticker.Stop()
			for {
				m.processDuePartition(workerCtx, workerID, workerCount)
				select {
				case <-workerCtx.Done():
					return
				case <-ticker.C:
				}
			}
		}(worker)
	}
	framework.SetModuleState("scheduler", framework.StateStarted, nil)
	return nil
}

func jobsModuleStarted() bool {
	for _, status := range framework.ModuleStatuses() {
		if status.Name == "jobs" {
			return status.State == framework.StateStarted
		}
	}
	return false
}

// Stop menghentikan ticker dan menunggu goroutine selesai.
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
	if m.db == nil {
		return nil
	}
	return m.db.PingContext(ctx)
}

func (m *module) processDue(ctx context.Context) {
	m.processDuePartition(ctx, 0, 1)
}

func (m *module) processDuePartition(ctx context.Context, workerID, workerCount int) {
	now := time.Now().UTC()
	// Startup checks the jobs module state; this config gate also protects direct processDue calls.
	jobsEnabled := m.app != nil && m.app.Config().JobsEnabled
	schedulesMu.RLock()
	list := make([]Schedule, 0, len(schedules))
	for _, schedule := range schedules {
		list = append(list, schedule)
	}
	schedulesMu.RUnlock()

	for _, schedule := range list {
		h := fnv.New32a()
		_, _ = h.Write([]byte(schedule.Name))
		if int(h.Sum32()%uint32(workerCount)) != workerID {
			continue
		}
		if schedule.Name == "" || schedule.Every <= 0 || schedule.JobName == "" {
			continue
		}
		enabled, ok := invokeEnabled(schedule)
		if !ok || !enabled {
			continue
		}
		lastRun, exists, err := m.lastRun(ctx, schedule.Name)
		if err != nil {
			log.Printf("module=scheduler schedule=%s action=last_run error=%v", schedule.Name, err)
			continue
		}
		if exists && now.Sub(lastRun) < schedule.Every {
			continue
		}
		if !jobsEnabled {
			log.Printf("module=scheduler schedule=%s action=enqueue skipped=jobs_disabled", schedule.Name)
			continue
		}

		payload := []byte(`{}`)
		if schedule.Payload != nil {
			payload, ok = invokePayload(schedule)
			if !ok {
				continue
			}
		}
		if _, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{
			Name:      schedule.JobName,
			Payload:   payload,
			RunAt:     now,
			DedupeKey: fmt.Sprintf("schedule:%s:%d", schedule.Name, now.UnixNano()/schedule.Every.Nanoseconds()),
		}); err != nil {
			log.Printf("module=scheduler schedule=%s action=enqueue error=%v", schedule.Name, err)
			continue
		}
		if err := m.recordRun(ctx, schedule.Name, now); err != nil {
			log.Printf("module=scheduler schedule=%s action=record_run error=%v", schedule.Name, err)
		}
	}
}

func invokeEnabled(schedule Schedule) (enabled bool, ok bool) {
	ok = true
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("module=scheduler schedule=%s action=enabled panic=%v", schedule.Name, recovered)
			enabled = false
			ok = false
		}
	}()
	if schedule.Enabled == nil {
		return true, true
	}
	return schedule.Enabled(), true
}

func invokePayload(schedule Schedule) (payload []byte, ok bool) {
	ok = true
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("module=scheduler schedule=%s action=payload panic=%v", schedule.Name, recovered)
			payload = nil
			ok = false
		}
	}()
	return schedule.Payload(), true
}

func (m *module) lastRun(ctx context.Context, name string) (time.Time, bool, error) {
	var value string
	err := m.db.QueryRowContext(ctx,
		`SELECT last_run_at FROM schedules WHERE name=?`,
		name,
	).Scan(&value)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	lastRun, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		log.Printf("module=scheduler schedule=%s action=parse_last_run recovering=true error=%v", name, err)
		return time.Time{}, false, nil
	}
	return lastRun, true, nil
}

func (m *module) recordRun(ctx context.Context, name string, at time.Time) error {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO schedules(name,last_run_at) VALUES (?,?)
		 ON CONFLICT(name) DO UPDATE SET last_run_at=excluded.last_run_at`,
		name, at.UTC().Format("2006-01-02T15:04:05.000000000Z07:00"),
	)
	return err
}
