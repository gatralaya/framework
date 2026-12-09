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
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	appid "github.com/gatralaya/framework/internal/framework/id"
)

// ErrRetryLater menandai kegagalan sementara yang tidak boleh menambah attempt.
var ErrRetryLater = errors.New("retry later")

// Job adalah data job SQLite.
type Job struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Payload     string `json:"-"`
	Status      string `json:"status"`
	RunAt       string `json:"run_at"`
	Attempts    int    `json:"attempts"`
	MaxAttempts int    `json:"max_attempts"`
	DedupeKey   string `json:"-"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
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
	_, _ = store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[2])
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
			return Job{}, err
		}
		if len(result.Documents) > 0 {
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
				return jobFromRecord(result.Documents[0]), nil
			}
		}
		return Job{}, err
	}
	return Job{
		ID: id, Name: name, Status: "pending", RunAt: runAt,
		Attempts: 0, MaxAttempts: maxAttempts, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func jobFromRecord(record collectionstore.Record) Job {
	name, _ := record.Metadata["name"].(string)
	status, _ := record.Metadata["status"].(string)
	attempts, _ := record.Metadata["attempts"].(int64)
	maxAttempts, _ := record.Metadata["max_attempts"].(int64)
	dedupeKey, _ := record.Metadata["dedupe_key"].(string)
	runAt, _ := record.Metadata["run_at"].(time.Time)
	updatedAt, _ := record.Metadata["updated_at"].(time.Time)
	createdAt := record.CreatedAt
	return Job{
		ID: record.ID, Name: name, Payload: string(record.Payload), Status: status,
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

	handlersMu.RLock()
	handler := handlers[job.Name]
	handlersMu.RUnlock()
	if handler == nil {
		q.retry(ctx, job, errors.New("handler tidak terdaftar"), false)
		return true
	}

	err = invokeHandler(handlerCtx, handler, []byte(job.Payload))
	updateCtx, updateCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer updateCancel()
	if err == nil {
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Metadata: map[string]any{
				"status": "done", "last_error": nil, "locked_by": nil, "locked_at": nil,
				"dedupe_key": nil, "updated_at": time.Now().UTC(),
			},
		})
		log.Printf("job.done job_id=%s name=%s attempts=%d", job.ID, job.Name, job.Attempts)
		return true
	}
	q.retry(ctx, job, err, true)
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
	if strings.HasPrefix(job.DedupeKey, "schedule:") {
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
			Metadata: map[string]any{"status": status, "last_error": lastError, "locked_by": nil, "locked_at": nil, "updated_at": time.Now().UTC()},
		})
	} else {
		_ = q.store.Update(updateCtx, collectionstore.JobsCollection, job.ID, collectionstore.DocumentPatch{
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
