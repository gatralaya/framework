// Package scheduler — tes scheduler interval dan persistensi.
package scheduler

import (
	"context"
	"log"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework"
	"github.com/gatralaya/framework/internal/modules/jobs"
)

func TestProcessDueEnqueuesOnceAndPersistsLastRun(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port: "0", DatabaseURL: ":memory:", JobsEnabled: true,
		JobsMaxWorkers: 1, JobsPollInterval: time.Millisecond,
		JobsDefaultTimeout: time.Second, JobsMaxRetries: 3, JobsBackoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	db := app.DB()
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(Migrations); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(jobs.Migrations); err != nil {
		t.Fatal(err)
	}

	cfg := framework.Config{
		JobsMaxWorkers:     1,
		JobsPollInterval:   time.Millisecond,
		JobsDefaultTimeout: time.Second,
		JobsMaxRetries:     3,
		JobsBackoff:        time.Millisecond,
	}
	jobs.ConfigureQueue(db.DB, cfg)

	setSchedules(t, map[string]Schedule{
		"test.schedule": {
			Name: "test.schedule", Every: time.Hour, JobName: "test.job",
			Payload: func() []byte { return []byte(`{"run":"daily"}`) },
		},
	})

	m := &module{app: app, db: db.DB}
	m.processDue(context.Background())

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE name='test.job'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("job count = %d, want 1", count)
	}

	var dedupeKey string
	if err := db.QueryRow(`SELECT dedupe_key FROM jobs WHERE name='test.job'`).Scan(&dedupeKey); err != nil {
		t.Fatal(err)
	}
	if dedupeKey == "" {
		t.Fatal("scheduler enqueue harus memakai dedupe key")
	}

	m.processDue(context.Background())
	if err := db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE name='test.job'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("job count after second tick = %d, want 1", count)
	}

	var lastRun string
	if err := db.QueryRow(`SELECT last_run_at FROM schedules WHERE name='test.schedule'`).Scan(&lastRun); err != nil {
		t.Fatal(err)
	}
	if lastRun == "" {
		t.Fatal("last_run_at tidak tersimpan")
	}
}

func TestProcessDueUsesEveryInsteadOfLockTTL(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port: "0", DatabaseURL: ":memory:", JobsEnabled: true,
		JobsMaxWorkers: 1, JobsPollInterval: time.Millisecond,
		JobsDefaultTimeout: time.Second, JobsMaxRetries: 3, JobsBackoff: time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	db := app.DB()
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(Migrations); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(jobs.Migrations); err != nil {
		t.Fatal(err)
	}

	jobs.ConfigureQueue(db.DB, framework.Config{
		JobsMaxWorkers:     1,
		JobsPollInterval:   time.Millisecond,
		JobsDefaultTimeout: time.Second,
		JobsMaxRetries:     3,
		JobsBackoff:        time.Millisecond,
	})
	setSchedules(t, map[string]Schedule{
		"test.short": {
			Name: "test.short", Every: 10 * time.Millisecond, JobName: "test.short.job",
		},
	})

	m := &module{app: app, db: db.DB}
	m.processDue(context.Background())
	time.Sleep(20 * time.Millisecond)
	m.processDue(context.Background())

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM jobs WHERE name='test.short.job'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("job count = %d, want 2 for interval shorter than former lock TTL", count)
	}
}

func TestSchedulerCallbacksRecoverPanic(t *testing.T) {
	enabled := Schedule{
		Name: "panic.enabled", Every: time.Hour, JobName: "panic.job",
		Enabled: func() bool { panic("enabled panic") },
	}
	if value, ok := invokeEnabled(enabled); value || ok {
		t.Fatalf("invokeEnabled = (%v, %v), want (false, false)", value, ok)
	}

	payload := Schedule{
		Name: "panic.payload", Payload: func() []byte { panic("payload panic") },
	}
	if value, ok := invokePayload(payload); value != nil || ok {
		t.Fatalf("invokePayload = (%v, %v), want (nil, false)", value, ok)
	}
}

func TestCorruptLastRunRecoversAsNeverRun(t *testing.T) {
	app, err := framework.New(framework.Config{Port: "0", DatabaseURL: ":memory:"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })
	if _, err := app.DB().Exec(Migrations); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB().Exec(`INSERT INTO schedules(name,last_run_at) VALUES ('corrupt','not-a-time')`); err != nil {
		t.Fatal(err)
	}
	m := &module{app: app, db: app.DB().DB}
	lastRun, exists, err := m.lastRun(context.Background(), "corrupt")
	if err != nil {
		t.Fatalf("lastRun: %v", err)
	}
	if exists || !lastRun.IsZero() {
		t.Fatalf("corrupt last_run = (%v, %v), want never-run", lastRun, exists)
	}
}

func TestDisabledJobsSchedulerSkipsEnqueue(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port: "0", DatabaseURL: ":memory:", JobsEnabled: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })
	if _, err := app.DB().Exec(Migrations); err != nil {
		t.Fatal(err)
	}
	if _, err := app.DB().Exec(jobs.Migrations); err != nil {
		t.Fatal(err)
	}
	jobs.ConfigureQueue(app.DB().DB, app.Config())
	setSchedules(t, map[string]Schedule{
		"disabled.jobs": {Name: "disabled.jobs", Every: time.Hour, JobName: "disabled.job"},
	})
	m := &module{app: app, db: app.DB().DB}
	m.processDue(context.Background())
	var count int
	if err := app.DB().QueryRow(`SELECT COUNT(*) FROM jobs`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("scheduler membuat %d job saat jobs disabled", count)
	}
}

func TestDisabledSchedulerCreatesNoGoroutine(t *testing.T) {
	m := &module{}
	app, err := framework.New(framework.Config{
		Port:             "0",
		DatabaseURL:      ":memory:",
		SchedulerEnabled: false,
		JobsEnabled:      false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })
	m.app = app
	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	before := runtime.NumGoroutine()
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); !strings.Contains(got, "module=scheduler state=disabled reason=scheduler_disabled") {
		t.Fatalf("scheduler disabled log = %q, want reason=scheduler_disabled", got)
	}
	time.Sleep(20 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+1 {
		t.Fatalf("disabled scheduler goroutine leak: before=%d after=%d", before, after)
	}
}

func TestSchedulerDisabledWhenJobsAreDisabled(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port:                  "0",
		DatabaseURL:           ":memory:",
		SchedulerEnabled:      true,
		SchedulerPollInterval: time.Millisecond,
		SchedulerMaxWorkers:   1,
		JobsEnabled:           false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })

	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	setSchedules(t, map[string]Schedule{
		"disabled.jobs": {Name: "disabled.jobs", Every: time.Hour, JobName: "disabled.job"},
	})

	m := &module{app: app}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m.cancel != nil {
		t.Fatal("scheduler harus disabled tanpa jobs dan tidak membuat ticker")
	}
	assertModuleState(t, "scheduler", framework.StateDisabled)
	if got := output.String(); !strings.Contains(got, "module=scheduler state=disabled reason=jobs_disabled") {
		t.Fatalf("scheduler disabled log = %q, want reason=jobs_disabled", got)
	}
}

func TestSchedulerDisabledWhenJobsModuleDidNotStart(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port:             "0",
		DatabaseURL:      ":memory:",
		SchedulerEnabled: true,
		JobsEnabled:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })

	previousState := moduleState("jobs")
	framework.SetModuleState("jobs", framework.StateDisabled, nil)
	t.Cleanup(func() {
		if previousState != "" {
			framework.SetModuleState("jobs", previousState, nil)
		}
	})

	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	m := &module{app: app}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m.cancel != nil {
		t.Fatal("scheduler harus disabled ketika modul jobs tidak started")
	}
	assertModuleState(t, "scheduler", framework.StateDisabled)
	if got := output.String(); !strings.Contains(got, "module=scheduler state=disabled reason=jobs_not_started") {
		t.Fatalf("scheduler disabled log = %q, want reason=jobs_not_started", got)
	}
}

func TestSchedulerLogsDisabledReasonWhenNoSchedules(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port:                  "0",
		DatabaseURL:           ":memory:",
		SchedulerEnabled:      true,
		SchedulerPollInterval: time.Millisecond,
		SchedulerMaxWorkers:   1,
		JobsEnabled:           true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })

	previousState := moduleState("jobs")
	framework.SetModuleState("jobs", framework.StateStarted, nil)
	t.Cleanup(func() {
		if previousState != "" {
			framework.SetModuleState("jobs", previousState, nil)
		}
	})

	setSchedules(t, map[string]Schedule{})

	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	m := &module{app: app}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m.cancel != nil {
		t.Fatal("scheduler tanpa schedule tidak boleh membuat ticker")
	}
	assertModuleState(t, "scheduler", framework.StateDisabled)
	if got := output.String(); !strings.Contains(got, "module=scheduler state=disabled reason=no_schedules") {
		t.Fatalf("scheduler disabled log = %q, want reason=no_schedules", got)
	}
}

func moduleState(name string) framework.ModuleState {
	for _, status := range framework.ModuleStatuses() {
		if status.Name == name {
			return status.State
		}
	}
	return ""
}

func assertModuleState(t *testing.T, name string, want framework.ModuleState) {
	t.Helper()
	if got := moduleState(name); got != want {
		t.Fatalf("%s state = %s, want %s", name, got, want)
	}
}

func setSchedules(t *testing.T, replacement map[string]Schedule) {
	t.Helper()
	schedulesMu.Lock()
	previous := schedules
	schedules = replacement
	schedulesMu.Unlock()

	t.Cleanup(func() {
		schedulesMu.Lock()
		schedules = previous
		schedulesMu.Unlock()
	})
}
