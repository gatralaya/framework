// Package jobs — implementasi enqueue, claim, retry, dan worker.
package jobs

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/gatralaya/framework/internal/framework"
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
	return &Queue{db: db, cfg: cfg}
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
		var existing Job
		err = q.db.QueryRowContext(ctx,
			`SELECT id,name,status,run_at,attempts,max_attempts,COALESCE(dedupe_key,''),created_at,updated_at
			 FROM jobs WHERE dedupe_key=? LIMIT 1`,
			req.DedupeKey,
		).Scan(&existing.ID, &existing.Name, &existing.Status, &existing.RunAt,
			&existing.Attempts, &existing.MaxAttempts, &existing.DedupeKey, &existing.CreatedAt, &existing.UpdatedAt)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Job{}, err
		}
	}

	_, err = q.db.ExecContext(ctx,
		`INSERT INTO jobs
		 (id,name,payload,status,run_at,attempts,max_attempts,dedupe_key,created_at,updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?)`,
		id, name, payload, "pending", runAt, 0, maxAttempts,
		nullableDedupe(req.DedupeKey), now, now,
	)
	if err != nil {
		if req.DedupeKey != "" {
			var existing Job
			dedupeErr := q.db.QueryRowContext(ctx,
				`SELECT id,name,status,run_at,attempts,max_attempts,COALESCE(dedupe_key,''),created_at,updated_at
				 FROM jobs WHERE dedupe_key=? LIMIT 1`,
				req.DedupeKey,
			).Scan(&existing.ID, &existing.Name, &existing.Status, &existing.RunAt,
				&existing.Attempts, &existing.MaxAttempts, &existing.DedupeKey, &existing.CreatedAt, &existing.UpdatedAt)
			if dedupeErr == nil {
				return existing, nil
			}
		}
		return Job{}, err
	}
	return Job{
		ID: id, Name: name, Status: "pending", RunAt: runAt,
		Attempts: 0, MaxAttempts: maxAttempts, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func nullableDedupe(key string) any {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	return key
}

func randomID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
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
		_, _ = q.db.ExecContext(updateCtx,
			`UPDATE jobs SET status='done',last_error=NULL,locked_by=NULL,locked_at=NULL,dedupe_key=NULL,updated_at=? WHERE id=?`,
			fixedTime(time.Now()), job.ID,
		)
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
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return Job{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	now := fixedTime(time.Now())
	row := tx.QueryRowContext(ctx,
		`SELECT id,name,payload,status,run_at,attempts,max_attempts,COALESCE(dedupe_key,''),created_at,updated_at
		 FROM jobs
		 WHERE status='pending' AND run_at<=?
		 ORDER BY run_at ASC
		 LIMIT 1`,
		now,
	)
	var job Job
	err = row.Scan(&job.ID, &job.Name, &job.Payload, &job.Status, &job.RunAt,
		&job.Attempts, &job.MaxAttempts, &job.DedupeKey, &job.CreatedAt, &job.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE jobs SET status='running',attempts=attempts+1,locked_by=?,locked_at=?,updated_at=? WHERE id=? AND status='pending'`,
		workerID, now, now, job.ID,
	)
	if err != nil {
		return Job{}, false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return Job{}, false, nil
	}
	job.Attempts++
	job.Status = "running"
	if err := tx.Commit(); err != nil {
		return Job{}, false, err
	}
	return job, true, nil
}

func (q *Queue) retry(ctx context.Context, job Job, jobErr error, canRetry bool) {
	updateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	now := fixedTime(time.Now())
	lastError := jobErr.Error()
	if len(lastError) > 2048 {
		lastError = lastError[:2048]
	}
	if canRetry && errors.Is(jobErr, ErrRetryLater) {
		backoff := q.cfg.JobsBackoff
		runAt := fixedTime(time.Now().Add(backoff))
		_, _ = q.db.ExecContext(updateCtx,
			`UPDATE jobs SET status='pending',run_at=?,attempts=CASE WHEN attempts>0 THEN attempts-1 ELSE 0 END,last_error=?,locked_by=NULL,locked_at=NULL,updated_at=? WHERE id=?`,
			runAt, lastError, now, job.ID,
		)
		return
	}
	if canRetry && job.Attempts < job.MaxAttempts {
		backoff := q.cfg.JobsBackoff
		for i := 1; i < job.Attempts && i < 10; i++ {
			backoff *= 2
		}
		runAt := fixedTime(time.Now().Add(backoff))
		_, _ = q.db.ExecContext(updateCtx,
			`UPDATE jobs SET status='pending',run_at=?,last_error=?,locked_by=NULL,locked_at=NULL,updated_at=? WHERE id=?`,
			runAt, lastError, now, job.ID,
		)
		return
	}
	status := "dead"
	if strings.HasPrefix(job.DedupeKey, "schedule:") {
		_, _ = q.db.ExecContext(updateCtx,
			`UPDATE jobs SET status=?,last_error=?,locked_by=NULL,locked_at=NULL,updated_at=? WHERE id=?`,
			status, lastError, now, job.ID,
		)
	} else {
		_, _ = q.db.ExecContext(updateCtx,
			`UPDATE jobs SET status=?,last_error=?,locked_by=NULL,locked_at=NULL,dedupe_key=NULL,updated_at=? WHERE id=?`,
			status, lastError, now, job.ID,
		)
	}
}

// recoverRunning mengembalikan job running basi ke pending saat startup/restart.
func (q *Queue) recoverRunning(ctx context.Context, ttl time.Duration) {
	cutoff := fixedTime(time.Now().Add(-ttl))
	_, err := q.db.ExecContext(ctx,
		`UPDATE jobs SET status='pending',locked_by=NULL,locked_at=NULL,
		 last_error='recovered from stale running state',updated_at=? 
		 WHERE status='running' AND (locked_at IS NULL OR locked_at<=?)`,
		fixedTime(time.Now()), cutoff,
	)
	if err != nil {
		log.Printf("job.recovery error=%q", err)
	}
}

// DeleteOlderThan menghapus job terminal lebih lama dari cutoff.
func (q *Queue) DeleteOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := q.db.ExecContext(ctx,
		`DELETE FROM jobs WHERE status IN ('done','dead') AND updated_at<=?`,
		fixedTime(cutoff),
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// MarshalPayload mengembalikan payload sebagai JSON terkompak.
func MarshalPayload(v any) ([]byte, error) {
	return json.Marshal(v)
}
