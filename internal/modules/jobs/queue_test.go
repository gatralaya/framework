// Package jobs — tes queue SQLite dan lifecycle worker.
package jobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	_ "modernc.org/sqlite"
)

func testQueue(t *testing.T) (*Queue, *framework.DB) {
	t.Helper()
	db, err := framework.Open(filepath.Join(t.TempDir(), "jobs.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	repo := NewRepository(db.DB)
	if err := repo.RunMigrations(); err != nil {
		t.Fatal(err)
	}
	cfg := framework.Config{
		JobsMaxWorkers:     1,
		JobsPollInterval:   10 * time.Millisecond,
		JobsDefaultTimeout: time.Second,
		JobsMaxRetries:     3,
		JobsBackoff:        10 * time.Millisecond,
	}
	return NewQueue(db.DB, cfg), db
}

func recordMetadata(record *collectionstore.Record, key string) (string, bool) {
	if record == nil {
		return "", false
	}
	value, ok := record.Metadata[key].(string)
	return value, ok
}

func waitJobStatus(t *testing.T, db *framework.DB, id, status string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		record, err := collectionstore.New(db.DB).Get(context.Background(), collectionstore.JobsCollection, id)
		got, _ := recordMetadata(record, "status")
		if err == nil && got == status {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("job %s tidak mencapai status %s", id, status)
}

func TestQueueHappyPath(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	RegisterHandler("test.done", func(_ context.Context, payload []byte) error {
		if string(payload) != `{"ok":true}` {
			t.Fatalf("payload = %s", payload)
		}
		return nil
	})
	job, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name:    "test.done",
		Payload: []byte(`{"ok":true}`),
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	q.Start(ctx, &wg)
	waitJobStatus(t, db, job.ID, "done")
	cancel()
	wg.Wait()
}

func TestQueueRetryThenDone(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	var attempts atomic.Int32
	RegisterHandler("test.retry", func(_ context.Context, _ []byte) error {
		if attempts.Add(1) < 2 {
			return errors.New("coba lagi")
		}
		return nil
	})
	job, err := q.Enqueue(context.Background(), EnqueueRequest{Name: "test.retry", Payload: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	q.Start(ctx, &wg)
	waitJobStatus(t, db, job.ID, "done")
	cancel()
	wg.Wait()
	if got := attempts.Load(); got != 2 {
		t.Fatalf("attempts = %d, want 2", got)
	}
}

func TestQueueDeadLetter(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	RegisterHandler("test.dead", func(_ context.Context, _ []byte) error {
		return errors.New("selalu gagal")
	})
	maxAttempts := 1
	job, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name: "test.dead", Payload: []byte(`{}`), MaxAttempts: &maxAttempts,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	q.Start(ctx, &wg)
	waitJobStatus(t, db, job.ID, "dead")
	cancel()
	wg.Wait()
}

func TestQueueRecoversHandlerPanic(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	RegisterHandler("test.panic", func(_ context.Context, _ []byte) error {
		panic("worker panic")
	})
	maxAttempts := 1
	job, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name: "test.panic", Payload: []byte(`{}`), MaxAttempts: &maxAttempts,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	q.Start(ctx, &wg)
	waitJobStatus(t, db, job.ID, "dead")
	cancel()
	wg.Wait()
}

func TestQueueDrainsBacklogInOnePoll(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	RegisterHandler("test.drain", func(_ context.Context, _ []byte) error {
		return nil
	})
	ids := make([]string, 0, 3)
	for i := 0; i < 3; i++ {
		job, err := q.Enqueue(context.Background(), EnqueueRequest{Name: "test.drain", Payload: []byte(`{}`)})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, job.ID)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	q.Start(ctx, &wg)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		done := true
		for _, id := range ids {
			record, err := collectionstore.New(db.DB).Get(context.Background(), collectionstore.JobsCollection, id)
			status, _ := recordMetadata(record, "status")
			if err != nil || status != "done" {
				done = false
				break
			}
		}
		if done {
			cancel()
			wg.Wait()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	wg.Wait()
	t.Fatal("backlog tidak selesai")
}

func TestQueueRecoversStaleRunningJob(t *testing.T) {
	q, db := testQueue(t)
	job, err := q.Enqueue(context.Background(), EnqueueRequest{Name: "test.stale", Payload: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := collectionstore.New(db.DB).Update(context.Background(), collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
		Metadata: map[string]any{"status": "running", "locked_by": "old-worker", "locked_at": time.Now().UTC().Add(-10 * time.Minute), "updated_at": time.Now().UTC()},
	}); err != nil {
		t.Fatal(err)
	}
	q.recoverRunning(context.Background(), 5*time.Minute)
	waitJobStatus(t, db, job.ID, "pending")
}

func TestWorkerLifetimeOutlivesStartupContext(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	processed := make(chan struct{}, 1)
	RegisterHandler("test.lifetime", func(_ context.Context, _ []byte) error {
		processed <- struct{}{}
		return nil
	})

	startCtx, startCancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	workerCtx, workerCancel := context.WithCancel(context.WithoutCancel(startCtx))
	var wg sync.WaitGroup
	q.Start(workerCtx, &wg)
	startCancel()
	time.Sleep(30 * time.Millisecond)

	job, err := q.Enqueue(context.Background(), EnqueueRequest{Name: "test.lifetime", Payload: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-processed:
	case <-time.After(2 * time.Second):
		workerCancel()
		wg.Wait()
		t.Fatal("worker tidak memproses job setelah context startup kedaluwarsa")
	}
	waitJobStatus(t, db, job.ID, "done")
	workerCancel()
	wg.Wait()
}

func TestQueueRecoversRecentRunningAtStartupWithTTLZero(t *testing.T) {
	q, db := testQueue(t)
	job, err := q.Enqueue(context.Background(), EnqueueRequest{Name: "test.recent", Payload: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := collectionstore.New(db.DB).Update(context.Background(), collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
		Metadata: map[string]any{"status": "running", "locked_by": "recent-worker", "locked_at": time.Now().UTC(), "updated_at": time.Now().UTC()},
	}); err != nil {
		t.Fatal(err)
	}
	q.recoverRunning(context.Background(), 0)
	waitJobStatus(t, db, job.ID, "pending")
}

func TestDedupeKeyReusableAfterTerminal(t *testing.T) {
	q, db := testQueue(t)
	handlersMu.Lock()
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	RegisterHandler("test.dedupe", func(_ context.Context, _ []byte) error { return nil })
	first, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name: "test.dedupe", Payload: []byte(`{}`), DedupeKey: "reuse",
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	q.Start(ctx, &wg)
	waitJobStatus(t, db, first.ID, "done")
	cancel()
	wg.Wait()
	second, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name: "test.dedupe", Payload: []byte(`{}`), DedupeKey: "reuse",
	})
	if err != nil {
		t.Fatal(err)
	}
	if second.ID == first.ID {
		t.Fatalf("dedupe key terminal tidak dapat dipakai ulang: %s", second.ID)
	}
}

func TestRetryLaterDoesNotIncrementAttempts(t *testing.T) {
	q, db := testQueue(t)
	maxAttempts := 3
	job, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name: "test.retry-later", Payload: []byte(`{}`), MaxAttempts: &maxAttempts,
	})
	if err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(db.DB)
	if err := store.Update(context.Background(), collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
		Metadata: map[string]any{"status": "running", "attempts": int64(1), "updated_at": time.Now().UTC()},
	}); err != nil {
		t.Fatal(err)
	}
	job.Attempts = 1
	q.retry(context.Background(), job, fmt.Errorf("%w: rate limit", ErrRetryLater), true)

	record, err := store.Get(context.Background(), collectionstore.JobsCollection, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	status, _ := record.Metadata["status"].(string)
	attempts, _ := record.Metadata["attempts"].(int64)
	if status != "pending" || attempts != 0 {
		t.Fatalf("retry-later state = (%s,%d), want (pending,0)", status, attempts)
	}
}

func TestClaimErrorsAreLoggedWithRateLimit(t *testing.T) {
	q, _ := testQueue(t)
	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	q.logClaimError(errors.New("database busy"))
	q.logClaimError(errors.New("database busy"))
	if got := strings.Count(output.String(), "job.claim"); got != 1 {
		t.Fatalf("claim log count = %d, want 1", got)
	}

	q.claimLogMu.Lock()
	q.lastClaimLogAt = time.Now().Add(-claimErrorLogInterval)
	q.claimLogMu.Unlock()
	q.logClaimError(errors.New("database still busy"))
	if got := strings.Count(output.String(), "job.claim"); got != 2 {
		t.Fatalf("claim log count after interval = %d, want 2", got)
	}
}

func TestScheduleDedupeRetainedAfterDead(t *testing.T) {
	q, db := testQueue(t)
	job, err := q.Enqueue(context.Background(), EnqueueRequest{
		Name: "test.schedule", Payload: []byte(`{}`), DedupeKey: "schedule:test.schedule:1",
	})
	if err != nil {
		t.Fatal(err)
	}
	job.DedupeKey = "schedule:test.schedule:1"
	q.retry(context.Background(), job, errors.New("failed"), false)

	record, err := collectionstore.New(db.DB).Get(context.Background(), collectionstore.JobsCollection, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	dedupeKey, _ := record.Metadata["dedupe_key"].(string)
	if dedupeKey != job.DedupeKey {
		t.Fatalf("schedule dedupe = %q, want retained %q", dedupeKey, job.DedupeKey)
	}
}

func TestDisabledJobsModuleCreatesNoWorker(t *testing.T) {
	cfg := framework.Config{
		DatabaseURL:        filepath.Join(t.TempDir(), "disabled.db"),
		JobsEnabled:        false,
		JobsMaxWorkers:     1,
		JobsPollInterval:   time.Millisecond,
		JobsDefaultTimeout: time.Second,
		JobsMaxRetries:     3,
		JobsBackoff:        time.Millisecond,
	}
	app, err := framework.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })

	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	m := &module{app: app}
	if err := m.Register(app); err != nil {
		t.Fatal(err)
	}
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if m.cancel != nil {
		t.Fatal("disabled jobs module harus tidak membuat worker/cancel")
	}
	statuses := framework.ModuleStatuses()
	for _, status := range statuses {
		if status.Name == "jobs" && status.State != framework.StateDisabled {
			t.Fatalf("jobs state = %s, want disabled", status.State)
		}
	}
	if got := output.String(); !strings.Contains(got, "module=jobs state=disabled reason=jobs_disabled") {
		t.Fatalf("jobs disabled log = %q, want reason=jobs_disabled", got)
	}
}

func TestJobsModuleLogsDisabledReasonWhenNoHandlers(t *testing.T) {
	cfg := framework.Config{
		DatabaseURL: filepath.Join(t.TempDir(), "no-handlers.db"),
		JobsEnabled: true,
	}
	app, err := framework.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })

	handlersMu.Lock()
	previousHandlers := handlers
	handlers = map[string]Handler{}
	handlersMu.Unlock()
	t.Cleanup(func() {
		handlersMu.Lock()
		handlers = previousHandlers
		handlersMu.Unlock()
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
		t.Fatal("jobs module tanpa handler harus tidak membuat worker")
	}
	if got := output.String(); !strings.Contains(got, "module=jobs state=disabled reason=no_handlers") {
		t.Fatalf("jobs disabled log = %q, want reason=no_handlers", got)
	}
}
