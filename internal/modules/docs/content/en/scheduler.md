---
title: Scheduler
description: An interval scheduler that only enqueues jobs, without a ticker when disabled.
section: Jobs, scheduler, and mailer
order: 2
---

## Overview

The `scheduler` module triggers work based on intervals. It **does not execute
work itself**; the scheduler only enqueues jobs into the [Job](job) queue.
Therefore, the scheduler is always paired with an active `jobs` module.

The scheduler is considered active only when all the following prerequisites
are met:

- `SCHEDULER_ENABLED=true`;
- `JOBS_ENABLED=true`;
- the `jobs` module is `started` (at least one handler is registered);
- at least one schedule is registered.

If any requirement is unmet, the scheduler remains `disabled`, no ticker is
created, and the schedules table is not queried.

## Registering a schedule

```go
scheduler.RegisterSchedule(scheduler.Schedule{
    Name:    "reports.weekly_digest",
    Every:   7 * 24 * time.Hour,
    JobName: "report.generate",
    Payload: func() []byte { return []byte(`{"scope":"weekly"}`) },
    Enabled: func() bool { return true }, // optional gate
})
```

| Field | Description |
|---|---|
| `Name` | Schedule identity; used to store `last_run_at` |
| `Every` | Interval between executions; must be greater than zero |
| `JobName` | Name of the job handler to enqueue |
| `Payload` | Payload function; evaluated when the job is enqueued, not at registration |
| `Enabled` | Optional gate for enabling or disabling one schedule |

## Behavior

- The scheduler supports only intervals (`Every`), not cron expressions.
- `last_run_at` is stored in the `schedules` table, preventing a schedule from
  running twice after a restart.
- Each invocation uses a `DedupeKey` based on the schedule name and interval
  bucket, so retries do not duplicate a job within the same window.
- Multiple workers share schedules deterministically using the name hash, so
  only one worker handles a schedule.
- Panics in `Enabled` or `Payload` are recovered and logged; the schedule is
  skipped without stopping the process.
- An omitted `Payload` uses `{}`.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `SCHEDULER_ENABLED` | `false` | Starts the ticker |
| `SCHEDULER_POLL_INTERVAL` | `30s` | How often schedules are checked (minimum 15s) |
| `SCHEDULER_MAX_WORKERS` | `1` | Number of checker goroutines (1–2) |

## Operations

- Every module lifecycle transition is logged as one
  `module=<name> state=<state>` line. When `scheduler` is `disabled`, the log
  includes `reason=`:
  - `scheduler_disabled` — `SCHEDULER_ENABLED=false`;
  - `jobs_disabled` — `JOBS_ENABLED=false`;
  - `jobs_not_started` — the `jobs` module is not `started`;
  - `no_schedules` — no schedules are registered.
- Skipped or failed executions are logged with the schedule name, for example
  `module=scheduler schedule=<name> action=enqueue error=...`.
- Module status can be checked through the private
  `GET /internal/health/modules` endpoint.
- Jobs triggered by the scheduler still follow the retry, timeout, and
  dead-letter behavior of [Job](job).
- For recurring email delivery, register a schedule that triggers a
  [mailer](mailer) job.

## Example uses

- Daily maintenance: delete old data, sessions, or terminal jobs.
- Periodic synchronization with an external service.
- Periodic reports or digests.
- Subscription and billing reminders.
- Lightweight health checks that enqueue an alert job when problems occur.
