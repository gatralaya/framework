// Package jobs — implementasi enqueue, claim, retry, dan worker.
package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gatralaya/framework/pkg/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	appid "github.com/gatralaya/framework/pkg/id"
)

// ErrRetryLater menandai kegagalan sementara yang tidak boleh menambah attempt.
var ErrRetryLater = errors.New("retry later")

// ErrSkipped menandai job yang dilewati worker tanpa pengiriman.
var ErrSkipped = errors.New("skipped")

var jobsActiveWorkers atomic.Int32

var (
	enqueueOutcomeCallback func(string, string)
	workerOutcomeCallback  func(string, string)
)

// SetEnqueueOutcomeCallback mendaftarkan callback hasil enqueue.
func SetEnqueueOutcomeCallback(fn func(string, string)) {
	enqueueOutcomeCallback = fn
}

// SetWorkerOutcomeCallback mendaftarkan callback hasil worker.
func SetWorkerOutcomeCallback(fn func(string, string)) {
	workerOutcomeCallback = fn
}

func payloadChannel(payload []byte) string {
	var value struct {
		Channel string `json:"channel"`
	}
	_ = json.Unmarshal(payload, &value)
	return value.Channel
}

func redactPayload(payload []byte) []byte {
	var value map[string]any
	if err := json.Unmarshal(payload, &value); err != nil {
		return []byte("{}")
	}
	delete(value, "code")
	result, err := json.Marshal(value)
	if err != nil {
		return []byte("{}")
	}
	return result
}

// Job adalah data job SQLite.
type Job struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Payload     string         `json:"-"`
	Status      string         `json:"status"`
	LastError   string         `json:"last_error,omitempty"`
	Result      map[string]any `json:"result,omitempty"`
	RunAt       string         `json:"run_at"`
	Attempts    int            `json:"attempts"`
	MaxAttempts int            `json:"max_attempts"`
	DedupeKey   string         `json:"-"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}

// Queue adalah queue SQLite in-process.
type Queue struct {
	db             *sql.DB
	store          *collectionstore.Store
	cfg            framework.Config
	claimLogMu     sync.Mutex
	lastClaimLogAt time.Time
}

const fixedTimeLayout = "2006-01-02T15:04:05.000000000Z07:00"
const claimErrorLogInterval = 10 * time.Second

func fixedTime(t time.Time) string {
	return t.UTC().Format(fixedTimeLayout)
}

// EnqueueRequest adalah permintaan memasukkan job.
type EnqueueRequest struct {
	Name        string
	Payload     []byte
	RunAt       time.Time
	MaxAttempts *int
	DedupeKey   string
}

// NewQueue membuat queue dengan konfigurasi aplikasi.
func NewQueue(db *sql.DB, cfg framework.Config) *Queue {
	store := collectionstore.New(db)
	spec := collectionstore.GlobalCollectionSpecs()[2]
	if _, err := store.EnsureCollection(context.Background(), spec); err != nil {
		// Migrasi kolom result untuk deployment lama.
		_ = store.AddField(context.Background(), spec.Name, collectionstore.Field{Key: "result", Type: collectionstore.FieldText})
		_, _ = store.EnsureCollection(context.Background(), spec)
	}
	return &Queue{db: db, store: store, cfg: cfg}
}

// Enqueue memasukkan job ke SQLite.
func (q *Queue) Enqueue(ctx context.Context, req EnqueueRequest) (Job, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return Job{}, errors.New("name wajib diisi")
	}
	if len(req.Payload) > maxPayloadBytes {
		return Job{}, errors.New("payload terlalu besar")
	}
	if req.RunAt.IsZero() {
		req.RunAt = time.Now().UTC()
	}
	maxAttempts := q.cfg.JobsMaxRetries
	if req.MaxAttempts != nil {
		maxAttempts = *req.MaxAttempts
	}
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	if maxAttempts > 11 {
		maxAttempts = 11
	}

	now := fixedTime(time.Now())
	runAt := fixedTime(req.RunAt)
	id, err := randomID()
	if err != nil {
		return Job{}, err
	}

	payload := string(req.Payload)
	if req.DedupeKey != "" {
		result, err := q.store.Search(ctx, collectionstore.JobsCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{Field: "dedupe_key", Op: collectionstore.OpEqual, Value: req.DedupeKey}},
			Limit:   1,
		})
		if err != nil {
			if enqueueOutcomeCallback != nil {
				enqueueOutcomeCallback(payloadChannel(req.Payload), "failure")
			}
			return Job{}, err
		}
		if len(result.Documents) > 0 {
			if enqueueOutcomeCallback != nil {
				enqueueOutcomeCallback(payloadChannel(req.Payload), "deduped")
			}
			return jobFromRecord(result.Documents[0]), nil
		}
	}
	runTime, _ := time.Parse(time.RFC3339Nano, runAt)
	metadata := map[string]any{
		"name": name, "status": "pending", "run_at": runTime,
		"attempts": int64(0), "max_attempts": int64(maxAttempts),
		"updated_at": time.Now().UTC(),
	}
	if req.DedupeKey != "" {
		metadata["dedupe_key"] = req.DedupeKey
	}
	_, err = q.store.Insert(ctx, collectionstore.JobsCollection, collectionstore.Document{
		ID: id, Payload: []byte(payload), ContentType: "application/json", Metadata: metadata,
	})
	if err != nil {
		if req.DedupeKey != "" {
			result, searchErr := q.store.Search(ctx, collectionstore.JobsCollection, collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{{Field: "dedupe_key", Op: collectionstore.OpEqual, Value: req.DedupeKey}},
				Limit:   1,
			})
			if searchErr == nil && len(result.Documents) > 0 {
				if enqueueOutcomeCallback != nil {
					enqueueOutcomeCallback(payloadChannel(req.Payload), "deduped")
				}
				return jobFromRecord(result.Documents[0]), nil
			}
		}
		if enqueueOutcomeCallback != nil {
			enqueueOutcomeCallback(payloadChannel(req.Payload), "failure")
		}
		return Job{}, err
	}
	if enqueueOutcomeCallback != nil {
		enqueueOutcomeCallback(payloadChannel(req.Payload), "success")
	}
	return Job{
		ID: id, Name: name, Status: "pending", RunAt: runAt,
		Attempts: 0, MaxAttempts: maxAttempts, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func (q *Queue) Get(ctx context.Context, id string) (Job, error) {
	record, err := q.store.Get(ctx, collectionstore.JobsCollection, id)
	if err != nil {
		return Job{}, err
	}
	return jobFromRecord(*record), nil
}

func jobFromRecord(record collectionstore.Record) Job {
	name, _ := record.Metadata["name"].(string)
	status, _ := record.Metadata["status"].(string)
	lastError, _ := record.Metadata["last_error"].(string)
	var result map[string]any
	if raw, ok := record.Metadata["result"].(string); ok && raw != "" {
		_ = json.Unmarshal([]byte(raw), &result)
	}
	attempts, _ := record.Metadata["attempts"].(int64)
	maxAttempts, _ := record.Metadata["max_attempts"].(int64)
	dedupeKey, _ := record.Metadata["dedupe_key"].(string)
	runAt, _ := record.Metadata["run_at"].(time.Time)
	updatedAt, _ := record.Metadata["updated_at"].(time.Time)
	createdAt := record.CreatedAt
	return Job{
		ID: record.ID, Name: name, Payload: string(record.Payload), Status: status,
		LastError: lastError, Result: result,
		RunAt: fixedTime(runAt), Attempts: int(attempts), MaxAttempts: int(maxAttempts),
		DedupeKey: dedupeKey,
		CreatedAt: fixedTime(createdAt), UpdatedAt: fixedTime(updatedAt),
	}
}

func randomID() (string, error) {
	return appid.NewULID()
}

// Start menjalankan worker poller berbatas.
func (q *Queue) Start(ctx context.Context, wg *sync.WaitGroup) {
	workerCount := q.cfg.JobsMaxWorkers
	if workerCount < 1 {
		workerCount = 1
	}
	q.recoverRunning(context.WithoutCancel(ctx), 0)
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			workerID := fmt.Sprintf("jobs-%d", worker)
			ticker := time.NewTicker(q.cfg.JobsPollInterval)
			defer ticker.Stop()
			for {
				processed := 0
				for processed < 100 {
					if !q.processDue(ctx, workerID) {
						break
					}
					processed++
				}
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
				}
			}
		}(i)
	}
}

func (q *Queue) processDue(ctx context.Context, workerID string) bool {
	job, ok, err := q.claim(ctx, workerID)
	if err != nil {
		q.logClaimError(err)
		return false
	}
	if !ok {
		return false
	}
	log.Printf("job.start job_id=%s name=%s attempts=%d", job.ID, job.Name, job.Attempts)
	handlerCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), q.cfg.JobsDefaultTimeout)
	defer cancel()

	// Lewati pengiriman bila OTP sudah kedaluwarsa agar kode kedaluwarsa
	// tidak dikirim. Dicatat sebagai "skipped" dan job ditutup tanpa retry.
	if expiresAt, ok := payloadExpiresAt([]byte(job.Payload)); ok && time.Now().UTC().After(expiresAt) {
		updateCtx, updateCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer updateCancel()
		redacted := redactPayload([]byte(job.Payload))
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Payload: &redacted,
			Metadata: map[string]any{
				"status": "done", "last_error": "skipped", "locked_by": nil, "locked_at": nil,
				"dedupe_key": nil, "updated_at": time.Now().UTC(),
			},
		})
		if workerOutcomeCallback != nil {
			workerOutcomeCallback(payloadChannel([]byte(job.Payload)), "skipped")
		}
		log.Printf("job.skipped job_id=%s name=%s", job.ID, job.Name)
		return true
	}

	handlersMu.RLock()
	handler := handlers[job.Name]
	handlersMu.RUnlock()
	if handler == nil {
		q.retry(ctx, job, errors.New("handler tidak terdaftar"), false)
		return true
	}

	handlerCtx = context.WithValue(handlerCtx, jobIDContextKey, job.ID)
	jobsActiveWorkers.Add(1)
	defer jobsActiveWorkers.Add(-1)
	err = invokeHandler(handlerCtx, handler, []byte(job.Payload))
	updateCtx, updateCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer updateCancel()
	if err == nil || errors.Is(err, ErrSkipped) {
		redacted := redactPayload([]byte(job.Payload))
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Payload: &redacted,
			Metadata: map[string]any{
				"status": "done", "last_error": nil, "locked_by": nil, "locked_at": nil,
				"dedupe_key": nil, "updated_at": time.Now().UTC(),
			},
		})
		if errors.Is(err, ErrSkipped) {
			_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
				Metadata: map[string]any{"last_error": "skipped", "updated_at": time.Now().UTC()},
			})
		}
		if workerOutcomeCallback != nil {
			if errors.Is(err, ErrSkipped) {
				workerOutcomeCallback(payloadChannel([]byte(job.Payload)), "skipped")
			} else {
				workerOutcomeCallback(payloadChannel([]byte(job.Payload)), "success")
			}
		}
		log.Printf("job.done job_id=%s name=%s attempts=%d", job.ID, job.Name, job.Attempts)
		return true
	}
	// tentukan retry vs dead sebelum retry()
	willRetry := job.Attempts < job.MaxAttempts
	q.retry(ctx, job, err, true)
	if workerOutcomeCallback != nil {
		if willRetry {
			workerOutcomeCallback(payloadChannel([]byte(job.Payload)), "retry")
		} else {
			workerOutcomeCallback(payloadChannel([]byte(job.Payload)), "dead")
		}
	}
	log.Printf("job.failed job_id=%s name=%s attempts=%d error=%q", job.ID, job.Name, job.Attempts, truncateError(err.Error()))
	return true
}

func (q *Queue) logClaimError(err error) {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return
	}
	now := time.Now()
	q.claimLogMu.Lock()
	if now.Sub(q.lastClaimLogAt) < claimErrorLogInterval {
		q.claimLogMu.Unlock()
		return
	}
	q.lastClaimLogAt = now
	q.claimLogMu.Unlock()
	log.Printf("job.claim error=%q", truncateError(err.Error()))
}

func payloadExpiresAt(payload []byte) (time.Time, bool) {
	var value struct {
		ExpiresAt string `json:"expires_at"`
	}
	if err := json.Unmarshal(payload, &value); err != nil || value.ExpiresAt == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, value.ExpiresAt)
	if err != nil {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func truncateError(value string) string {
	if len(value) > 2048 {
		return value[:2048]
	}
	return value
}

func invokeHandler(ctx context.Context, handler Handler, payload []byte) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("panic worker: %v", recovered)
		}
	}()
	return handler(ctx, payload)
}

func (q *Queue) claim(ctx context.Context, workerID string) (Job, bool, error) {
	now := time.Now().UTC()
	record, err := q.store.FindOneAndUpdate(ctx, collectionstore.JobsCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{
			{Field: "status", Op: collectionstore.OpEqual, Value: "pending"},
			{Field: "run_at", Op: collectionstore.OpLessEq, Value: now},
		},
		SortBy: "run_at",
		Limit:  1,
	}, collectionstore.UpdateOps{
		Set:       map[string]any{"status": "running", "locked_by": workerID, "locked_at": now, "updated_at": now},
		Increment: map[string]any{"attempts": int64(1)},
	})
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	job := jobFromRecord(*record)
	job.Status = "running"
	return job, true, nil
}

func (q *Queue) retry(ctx context.Context, job Job, jobErr error, canRetry bool) {
	updateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	lastError := jobErr.Error()
	if len(lastError) > 2048 {
		lastError = lastError[:2048]
	}
	if canRetry && errors.Is(jobErr, ErrRetryLater) {
		backoff := q.cfg.JobsBackoff
		runAt := fixedTime(time.Now().Add(backoff))
		attempts := int64(job.Attempts)
		if attempts > 0 {
			attempts--
		}
		runTime, _ := time.Parse(time.RFC3339Nano, runAt)
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Metadata: map[string]any{"status": "pending", "run_at": runTime, "attempts": attempts,
				"last_error": lastError, "locked_by": nil, "locked_at": nil, "updated_at": time.Now().UTC()},
		})
		return
	}
	if canRetry && job.Attempts < job.MaxAttempts {
		backoff := q.cfg.JobsBackoff
		for i := 1; i < job.Attempts && i < 10; i++ {
			backoff *= 2
		}
		runAt := fixedTime(time.Now().Add(backoff))
		runTime, _ := time.Parse(time.RFC3339Nano, runAt)
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Metadata: map[string]any{"status": "pending", "run_at": runTime, "last_error": lastError,
				"locked_by": nil, "locked_at": nil, "updated_at": time.Now().UTC()},
		})
		return
	}
	status := "dead"
	redacted := redactPayload([]byte(job.Payload))
	if strings.HasPrefix(job.DedupeKey, "schedule:") {
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Payload:  &redacted,
			Metadata: map[string]any{"status": status, "last_error": lastError, "locked_by": nil, "locked_at": nil, "updated_at": time.Now().UTC()},
		})
	} else {
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Payload:  &redacted,
			Metadata: map[string]any{"status": status, "last_error": lastError, "locked_by": nil, "locked_at": nil, "dedupe_key": nil, "updated_at": time.Now().UTC()},
		})
	}
}

// recoverRunning mengembalikan job running basi ke pending saat startup/restart.
func (q *Queue) recoverRunning(ctx context.Context, ttl time.Duration) {
	cutoff := time.Now().UTC().Add(-ttl)
	result, err := q.store.Search(ctx, collectionstore.JobsCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{Field: "status", Op: collectionstore.OpEqual, Value: "running"}},
		Limit:   collectionstore.MaxSearchLimit,
	})
	if err != nil {
		log.Printf("job.recovery error=%q", err)
		return
	}
	for _, record := range result.Documents {
		locked, _ := record.Metadata["locked_at"].(time.Time)
		if !locked.IsZero() && locked.After(cutoff) {
			continue
		}
		if err := q.store.Update(ctx, collectionstore.JobsCollection, record.ID, collectionstore.DocumentPatch{
			Metadata: map[string]any{"status": "pending", "locked_by": nil, "locked_at": nil,
				"last_error": "recovered from stale running state", "updated_at": time.Now().UTC()},
		}); err != nil {
			log.Printf("job.recovery error=%q", err)
		}
	}
}

// DeleteOlderThan menghapus job terminal lebih lama dari cutoff.
func (q *Queue) DeleteOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	var deleted int64
	for _, status := range []string{"done", "dead"} {
		result, err := q.store.Search(ctx, collectionstore.JobsCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{
				{Field: "status", Op: collectionstore.OpEqual, Value: status},
				{Field: "updated_at", Op: collectionstore.OpLessEq, Value: cutoff},
			},
			Limit: collectionstore.MaxSearchLimit,
		})
		if err != nil {
			return deleted, err
		}
		for _, record := range result.Documents {
			if err := q.store.Delete(ctx, collectionstore.JobsCollection, record.ID); err != nil {
				return deleted, err
			}
			deleted++
		}
	}
	return deleted, nil
}

// MarshalPayload mengembalikan payload sebagai JSON terkompak.
func MarshalPayload(v any) ([]byte, error) {
	return json.Marshal(v)
}

// InWorker reports whether the current goroutine is running inside a job worker.
func InWorker() bool {
	return jobsActiveWorkers.Load() > 0
}
