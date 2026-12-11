---
title: Module usage example
description: A complete pattern for using jobs, the scheduler, and mailer inside a Gatra Framework module.
section: Features
order: 6
---

## Overview

This page demonstrates an end-to-end pattern for a fictional `orders` module:

1. Register job handlers and schedules when the module loads;
2. Enqueue jobs from an HTTP handler;
3. Run heavy work in a job handler;
4. Send email from the job handler or service.

All registrations occur in `Register`, before workers start. After the
application's `Start`, the `jobs` and `scheduler` modules become active only if
configuration and prerequisites are satisfied.

Example module structure:

```text
internal/modules/orders/
├── module.go
├── handler.go
├── service.go
└── repository.go
```

## 1. Register handlers and schedules

`module.go`:

```go
func init() {
    framework.RegisterModuleNamed("orders", Register)
}

func Register(a *framework.App) {
    repo := NewRepository(a.DB().DB)
    if err := repo.RunMigrations(); err != nil {
        panic("orders migrations: " + err.Error())
    }

    service := NewService(repo)
    handler := NewHandler(service)

    // Registering job handlers does not start a goroutine.
    jobs.RegisterHandler("orders.export", service.ExportJob)
    jobs.RegisterHandler("orders.notify_paid", service.NotifyPaidJob)

    // The schedule only enqueues a job; it does not execute the work.
    scheduler.RegisterSchedule(scheduler.Schedule{
        Name:    "orders.daily_export",
        Every:   24 * time.Hour,
        JobName: "orders.export",
        Payload: func() []byte { return []byte(`{"scope":"daily"}`) },
        Enabled: func() bool { return a.Config().Env == "production" },
    })

    a.RegisterMount(framework.Group{
        Prefix: "",
        Routes: routes(handler),
    })
}
```

Register schedules in `Register`. Adding a schedule after the application is
running does not start a ticker that was previously `disabled`.

## 2. Enqueue a job from an HTTP handler

`handler.go`:

```go
type exportRequest struct {
    UserID string `json:"user_id"`
    Scope  string `json:"scope"`
}

func (h *Handler) requestExport(w http.ResponseWriter, r *http.Request) {
    userID, ok := framework.CurrentUser(r)
    if !ok {
        framework.ErrorJSON(w, http.StatusUnauthorized, framework.T(framework.Resolve(r), "err.unauthorized"))
        return
    }

    payload, err := json.Marshal(exportRequest{UserID: userID, Scope: "monthly"})
    if err != nil {
        framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.invalid_body"))
        return
    }

    job, err := jobs.Enqueue(r.Context(), jobs.EnqueueRequest{
        Name:      "orders.export",
        Payload:   payload,
        DedupeKey: "orders:export:" + userID + ":" + time.Now().UTC().Format("2006-01"),
    })
    if err != nil {
        framework.ErrorJSON(w, http.StatusInternalServerError, framework.T(framework.Resolve(r), "err.orders_failed"))
        return
    }

    framework.JSON(w, http.StatusAccepted, map[string]string{"job_id": job.ID})
}
```

Add the `err.orders_failed` key to `locales/id.json` and `locales/en.json`.

Return `202 Accepted` with `job_id` so the client can monitor the work without
waiting for it to finish.

## 3. Run work in a job handler

`service.go`:

```go
func (s *Service) ExportJob(ctx context.Context, payload []byte) error {
    var req exportRequest
    if err := json.Unmarshal(payload, &req); err != nil {
        return err
    }
    if err := ctx.Err(); err != nil {
        return err
    }

    // Heavy work: query data, create files, or call external APIs.
    return s.repository.WriteMonthlyExport(ctx, req.UserID, req.Scope)
}
```

Important handler rules:

- Respect `ctx` so timeout and shutdown handling continue to work;
- Return an error so the job is retried according to the backoff policy;
- Make the handler idempotent because the same job may run again;
- Keep the payload below 64 KB and store an ID reference for large data.

## 4. Send email from a job

```go
type paidEvent struct {
    Email  string `json:"email"`
    OrderID string `json:"order_id"`
}

func (s *Service) NotifyPaidJob(ctx context.Context, payload []byte) error {
    var event paidEvent
    if err := json.Unmarshal(payload, &event); err != nil {
        return err
    }

    return mailer.Send(ctx, mailer.Email{
        To:      event.Email,
        Subject: "Pembayaran diterima",
        Text:    "Pesanan " + event.OrderID + " sudah dibayar.",
    })
}
```

Enqueue the job after payment succeeds:

```go
payload, _ := json.Marshal(paidEvent{Email: email, OrderID: orderID})
_, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{
    Name:    "orders.notify_paid",
    Payload: payload,
})
```

If `MAILER_PROVIDER=smtp`, `mailer.Send` enqueues a `mail.send` job and the
`jobs` worker delivers it. If mailer is disabled, the `noop` provider returns
`nil` without actually sending email. Do not assume that email was sent without
checking configuration.

## 5. Enable and verify

```env
JOBS_ENABLED=true
SCHEDULER_ENABLED=true
MAILER_ENABLED=true
MAILER_PROVIDER=log
```

- `JOBS_ENABLED=false`: `Enqueue` still writes a row to the `jobs` table, but
  no worker executes it.
- The scheduler is active only if the `jobs` module is `started`.
- `MAILER_ENABLED=false`: delivery becomes `noop`, not an error.
- Check `GET /internal/health/modules` to inspect module state.
- Correlate executions through `job_id` in `job.start`, `job.done`, and
  `job.failed` logs.

## Module checklist

- [ ] The module is imported with a blank import in `internal/framework/builtins/modules.go`.
- [ ] Job handlers are registered in `Register`, not during a request.
- [ ] Schedules are registered in `Register` with stable names.
- [ ] Payloads are small, validated, and contain no unnecessary sensitive data.
- [ ] Handlers respect `ctx` and are safe to run again.
- [ ] `DedupeKey` is used for user actions that must not occur twice.
- [ ] Email is verified against the active provider rather than assumed delivered.

## Real-world references

The `tasks` module uses the same pattern: the `tasks.maintenance` handler and
`tasks.daily_maintenance` schedule are registered in
`internal/modules/tasks/module.go`. Use that module as a template when adding
background work to another module.

See [Job](job), [Scheduler](scheduler), and [Mailer](mailer) for details about
each module's behavior and configuration.
