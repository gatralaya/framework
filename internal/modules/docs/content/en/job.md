---
title: Job
description: A persistent SQLite job queue for asynchronous work with retry, timeout, and dead-letter handling.
section: Features
order: 3
---

## Overview

The `jobs` module provides a persistent SQLite job queue and an in-process
worker. The module is **enabled by default** (`JOBS_ENABLED=true`); set
`JOBS_ENABLED=false` to disable it. While disabled, Gatra Framework does not run
a worker, perform polling, or open additional connections.

Use `jobs` when work:

- does not need to finish within an HTTP request,
- requires automatic retries or a delay before execution,
- must continue after a process restart.

For work that must finish before a response is sent, call the regular service
directly. A job queue is not a replacement for synchronous invocation.

## Workflow

1. Register handlers when the module loads. This step does not create a
   goroutine.
2. Enqueue jobs from HTTP handlers, services, or the [scheduler](scheduler).
3. A worker retrieves due `pending` jobs, executes them, and marks them `done`,
   reschedules them, or marks them `dead`.

```go
// Registering this handler does not start a worker.
jobs.RegisterHandler("report.generate", func(ctx context.Context, payload []byte) error {
    var req ReportRequest
    if err := json.Unmarshal(payload, &req); err != nil {
        return err
    }
    return generateReport(ctx, req)
})
```

```go
payload, _ := json.Marshal(ReportRequest{UserID: userID})
_, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{
    Name:      "report.generate",
    Payload:   payload,
    RunAt:     time.Now().Add(2 * time.Minute), // optional: schedule the job later
    DedupeKey: "report:" + userID,              // optional: prevent duplicates
})
```

## Important behavior

| Aspect | Behavior |
|---|---|
| Job status | `pending`, `running`, `done`, and `dead` |
| Retry | Transient failures are retried with exponential backoff until `JOBS_MAX_RETRIES`, then become `dead` |
| Timeout | Every handler receives a context limited by `JOBS_DEFAULT_TIMEOUT` |
| Idempotency | `DedupeKey` prevents another job with the same key from being created while the job remains unfinished |
| Unknown handler | The job immediately becomes `dead` and is not retried |
| Panic | Recovered and treated as a job failure; the process remains alive |
| Recovery | Stale `running` jobs are returned to `pending` when the worker starts |
| Payload | Maximum 64 KB; store an ID reference for large data |

For scheduled jobs, `DedupeKey` is preserved when the job becomes `dead`, so
recovery or restart does not send the same job in the same time window.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `JOBS_ENABLED` | `true` | Starts the worker |
| `JOBS_MAX_WORKERS` | `1` | Worker count (1–2) |
| `JOBS_POLL_INTERVAL` | `5s` | Delay between polling cycles (minimum 2s) |
| `JOBS_DEFAULT_TIMEOUT` | `30s` | Execution time limit for one job |
| `JOBS_MAX_RETRIES` | `3` | Maximum attempts per job |
| `JOBS_BACKOFF` | `5s` | Initial backoff between attempts |

## Operations

- Every module lifecycle transition is logged as one
  `module=<name> state=<state>` line. When `jobs` is `disabled`, the log includes
  `reason=`:
  - `jobs_disabled` — `JOBS_ENABLED=false`;
  - `no_handlers` — no handlers are registered.
- Job execution is logged as `job.start`, `job.done`, and `job.failed`, with
  `job_id` for log correlation.
- Module status can be checked through the private
  `GET /internal/health/modules` endpoint.
- [Scheduler](scheduler) only enqueues jobs in this queue; the `jobs` module
  must be `started` for the scheduler to become active.
- [Mailer](mailer) uses the `mail.send` job when the SMTP provider is used.

## Example uses

- Sending email or notifications outside the request path.
- Generating reports, CSV exports, or PDFs.
- Calling third-party APIs with automatic retries.
- Running reminders or delayed follow-ups (`RunAt` in the future).
- Cleaning up old data periodically.
- Processing idempotent operations such as "send invoice #123".

## Limitations

The queue runs in the same process as the web server and uses the same SQLite
database. This keeps deployment simple, but it is not a replacement for a
distributed queue under very heavy load or across many nodes.
