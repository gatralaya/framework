---
title: Mailer
description: An email delivery interface with noop, log, and SMTP providers delivered through the job queue.
section: Jobs, scheduler, and mailer
order: 3
---

## Overview

The `mailer` module provides a single interface for sending email. Call
`mailer.Send` from application code; do not use `net/smtp` directly. The module
is optional and **disabled by default**.

When `MAILER_ENABLED=false`, the active provider is `noop`: `Send` returns `nil`
without opening a network connection.

## Sending email

```go
err := mailer.Send(ctx, mailer.Email{
    To:      "user@example.com",
    Subject: "Laporan mingguan",
    Text:    "Laporan Anda sudah siap.",
    HTML:    "<p>Laporan Anda sudah siap.</p>",
})
```

## Providers

| Provider | Behavior |
|---|---|
| `noop` | Does nothing; used while mailer is disabled |
| `log` | Writes a summary to logs; suitable for development |
| `smtp` | Sends through SMTP via the job queue |

The provider is selected through `MAILER_PROVIDER`. Unknown values fall back to
`noop`.

## SMTP through the job queue

If `MAILER_PROVIDER=smtp`, `mailer.Send` enqueues a `mail.send` job; the
[Job](job) worker establishes the connection and performs delivery. This is
intentional so an HTTP request is not held up by an SMTP connection.

Consequences:

- `JOBS_ENABLED` must be `true`; otherwise SMTP delivery is rejected with an
  error.
- Retry, timeout, and dead-letter handling follow the [Job](job)
  configuration.
- Delivery is limited by `MAILER_MAX_WORKERS` and `MAILER_RATE_PER_MIN`.
- Temporary failures can be retried; permanent failures end as `dead` jobs.

## Configuration

| Variable | Default | Description |
|---|---|---|
| `MAILER_ENABLED` | `false` | Enables the mailer |
| `MAILER_PROVIDER` | `log` | `log` or `smtp` |
| `MAILER_FROM` | `noreply@example.local` | Sender address |
| `MAILER_SMTP_HOST` | empty | SMTP host |
| `MAILER_SMTP_PORT` | `587` | SMTP port |
| `MAILER_SMTP_USER` | empty | SMTP username |
| `MAILER_SMTP_PASS` | empty | SMTP password |
| `MAILER_SMTP_TLS_REQUIRED` | `true` | Require STARTTLS/SMTP TLS; set to `false` only for local relays such as MailHog |
| `MAILER_MAX_WORKERS` | `1` | Concurrent SMTP delivery limit (1–2) |
| `MAILER_RATE_PER_MIN` | `30` | Email limit per minute |

## Security and TLS

- Connections use a 10-second timeout and respect the context deadline.
- Port `465` uses implicit TLS; other ports use STARTTLS if available.
- The minimum TLS version is 1.2.
- STARTTLS is required by default. Set `MAILER_SMTP_TLS_REQUIRED=false` only
  for a local relay that intentionally does not use TLS.
- Sender addresses, recipient addresses, and subjects are rejected if they
  contain header characters (`\r` or `\n`) to prevent header injection.
- `MAILER_FROM` must be a valid email address.

## Operations

- Every module lifecycle transition is logged as one
  `module=<name> state=<state>` line. When `mailer` is `disabled`, the log
  includes `reason=mailer_disabled` (`MAILER_ENABLED=false`).
- The `log` provider records `mail.log subject=<subject>` without message
  content.
- SMTP delivery appears as a `mail.send` job; correlation uses `job_id` in
  [Job](job) logs.
- Module status can be checked through the private
  `GET /internal/health/modules` endpoint.
- For recurring email, register a [scheduler](scheduler) schedule that triggers
  a `mail.send` job or an application handler that calls `mailer.Send`.

## Example uses

- Account verification, password reset, and email-change confirmation.
- Task notifications, comments, or status changes.
- Welcome emails and onboarding.
- Invoices, receipts, or payment confirmations.
- Admin alerts when a job becomes `dead` or a health check fails.
- Weekly digests and automated reports.

## Limitations

A single message has one recipient (`To`); CC, BCC, and attachments are not
supported. For those needs, send multiple messages or use a dedicated email
service. Delivery runs in the same process as the web server, so it is not a
replacement for a distributed email service at very high volume.
