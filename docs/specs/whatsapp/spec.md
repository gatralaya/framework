# WhatsApp (OTP + Bot) — Specification

**Status:** Approved
**Approved:** 2026-12-21 by user
**Owner/approver:** TBD
**Updated:** 2026-12-21
**Related:** `docs/requirements/wa-task/spec.md`, `internal/modules/auth`, `internal/framework/core`
**Module placement (latest instruction):** `internal/modules/whatsapp` (public module). If placement changes to `internal/private/whatsapp`, move this spec to `docs/requirements/whatsapp/spec.md`.

## 1. Problem and context

The app needs to send one-time passcodes (OTP) through WhatsApp in addition to email. It also needs one bot that handles requests from users. Today the app has no WhatsApp capability. The first release is a proof of concept (POC) for one WhatsApp number only.

## 2. Goals and success measures

- Send an OTP to a user's WhatsApp number and verify it.
- Run one bot that replies to user requests.
- Keep memory and disk use small on 2 vCPU and 1 GB RAM.
- Store data in SQLite only.
- Keep message history for 24 hours, then delete it.

Success measure: all acceptance criteria in section 8 pass on a single POC number.

## 3. Scope and non-goals

In scope:

- One WhatsApp account managed by `whatsmeow`.
- SQLite storage with a pure-Go driver (`modernc.org/sqlite`).
- Pairing through a QR code, shown once.
- OTP send and verify with expiry, single use, and attempt limits.
- A small bot command router (`help`, `status`, `ping`, plus extensible handlers).
- Inbound and outbound message log.
- Hourly cleanup of records older than 24 hours.
- Status endpoint for connection state.
- Optional integration point so `auth` can send OTP through WhatsApp.

Non-goals:

- Multiple WhatsApp numbers.
- Groups, broadcasts, or media.
- Full natural-language understanding.
- Multi-tenant routing beyond one POC number.
- Production SLA, high availability, or horizontal scaling.
- Commercial license resolution for GPL dependencies.

## 4. Actors and workflows

Actors:

- User: requests an OTP or sends a bot command.
- Operator: scans the QR code once to pair the POC number.
- System: sends OTP, verifies codes, replies to bot commands, and cleans old data.

Workflows:

1. Pairing:
   - Operator opens the status page and scans the QR code.
   - The session is saved in SQLite.
   - After restart, the session is reused without a new QR code.
2. OTP:
   - Auth or another caller asks the module to send an OTP to a phone number.
   - The module sends the code through WhatsApp and stores a hashed code with a short expiry.
   - The user submits the code; the module verifies it once and marks it used.
3. Bot:
   - A user sends a text message to the POC number.
   - The module parses the command and replies.
   - Unknown commands receive a help message.
4. Cleanup:
   - Every hour, the module deletes message log records and expired OTP records older than 24 hours.

## 5. Requirements

### FR-01 [Must] Module registration
The module must register as a public module through `init()` and `framework.RegisterModule` (or the equivalent used by public modules).

### FR-02 [Must] Single client lifecycle
The module must start one WhatsApp client, reconnect with backoff on disconnect, expose health, and stop cleanly on shutdown.

### FR-03 [Must] Send OTP
The module must send an OTP message to an E.164 phone number and return a message ID.

### FR-04 [Must] Store OTP safely
The module must store OTP records with a hashed code, a 5-minute expiry, single-use semantics, and a maximum of 5 verification attempts per code.

### FR-05 [Must] Verify OTP
The module must verify a submitted code and phone number. It must return success only once per code and reject expired or over-limit codes.

### FR-06 [Must] Rate limiting
The module must limit OTP send requests per phone number and per source address.

### FR-07 [Must] Bot command router
The module must parse inbound text messages and route `help`, `status`, and `ping` to handlers. Unknown input must receive a help reply.

### FR-08 [Must] Message log
The module must store inbound and outbound text messages with timestamps. It must not store media.

### FR-09 [Must] Cleanup
The module must delete message log records and expired OTP records older than 24 hours. The job must run at least once per hour.

### FR-10 [Must] Status endpoint
The module must expose connection status, last seen time, and whether a QR code is available.

### FR-11 [Should] Auth integration
The `auth` module should be able to send an OTP through the WhatsApp module behind a feature flag. The WhatsApp module must expose a stable function for this.

### FR-12 [Could] Phone-to-user mapping
The module may map a phone number to a user ID for bot commands that need user context.

### NFR-01 [Must] Pure Go build
The module must build with `CGO_ENABLED=0`. It must use the `sqlite` driver (`modernc.org/sqlite`), not `sqlite3` (`mattn/go-sqlite3`).

### NFR-02 [Must] Resource use
The POC must run on 2 vCPU and 1 GB RAM with one active WhatsApp number and text-only traffic.

### NFR-03 [Must] Retention
Message log records and expired OTP records must be deleted after 24 hours.

### NFR-04 [Must] Secret handling
OTP codes must be hashed. Logs must not contain OTP codes or message bodies. Session files must use restrictive permissions.

### NFR-05 [Must] Concurrency
Sends must be serialized. Client access must be safe for concurrent requests.

### NFR-06 [Should] License awareness
The module depends on `whatsmeow`, which depends on GPL-3.0 `libsignal`. This is acceptable for an AGPL POC. Commercial closed-source distribution needs a separate decision.

### NFR-07 [Should] Operational risk
The module uses an unofficial WhatsApp client. Account bans are possible. The POC must not be presented as production-grade.

## 6. Data, interfaces, and constraints

Storage:

- One SQLite file for the POC number, for example `data/whatsapp.db`.
- `whatsmeow` manages its own session tables in the same file.
- Additional tables:
  - `otp_requests`: `id`, `phone`, `code_hash`, `created_at`, `expires_at`, `used_at`, `attempts`.
  - `message_log`: `id`, `direction`, `phone`, `body`, `created_at`.
- No tenant database is used for the POC number.

Interfaces:

- `POST /api/whatsapp/otp/send` with `phone` returns a message ID.
- `POST /api/whatsapp/otp/verify` with `phone` and `code` returns success or failure.
- `GET /api/whatsapp/status` returns connection state, last seen time, and QR availability.
- Internal function `SendOTP(ctx, phone, code) error` for auth integration.
- Bot command handlers registered in code.

Constraints:

- Phone numbers must be normalized to E.164 before storage and sending.
- OTP TTL is 5 minutes.
- OTP codes are 6 digits.
- Message history is retained for 24 hours.
- No media download or upload.
- One client only.

## 7. Decisions, assumptions, risks, and open questions

Decisions agreed:

- One number POC.
- SQLite only.
- 24-hour retention.
- OTP plus bot.
- Pure-Go build.

Decisions resolved on 2026-12-21:

- OQ-1: No additional bot commands in the first POC.
- OQ-2: WhatsApp OTP runs beside email OTP.
- OQ-3: Phone-to-user mapping is enabled.
- OQ-4: Only `root@gatralaya.com` may view the QR pairing page.
- OQ-6: The GPL dependency is accepted for this POC; the module is public.

Open question:

- OQ-5: Rate limit values for OTP sends. Approved default: 5 sends per phone per hour and 20 sends per source address per hour.

Assumptions:

- An operator can scan the QR code.
- Users have WhatsApp installed.
- The POC number can send messages to users.

Risks:

- WhatsApp account ban.
- `whatsmeow` protocol changes.
- GPL-3.0 dependency affects commercial distribution.
- Reconnect loops under poor network.

## 8. Acceptance criteria

- AC-01 (FR-01, FR-02): The module starts, shows a QR code, pairs successfully, and reports connected status.
- AC-02 (FR-02): After restart, the paired session reconnects without a new QR code.
- AC-03 (FR-03, FR-04): A valid OTP send request returns a message ID and stores a hashed code with a 5-minute expiry.
- AC-04 (FR-05): A correct code verifies once; an expired or wrong code fails; a sixth attempt fails.
- AC-05 (FR-06): Repeated OTP send requests beyond the limit are rejected.
- AC-06 (FR-07): Inbound `help`, `status`, and `ping` produce the expected replies; unknown input produces help.
- AC-07 (FR-08, FR-09): Message log records older than 24 hours are deleted by the hourly job; newer records remain.
- AC-08 (FR-10): Status endpoint reports connection state and QR availability.
- AC-09 (NFR-01, NFR-02): The module builds with `CGO_ENABLED=0` and runs on 2 vCPU and 1 GB RAM.
- AC-10 (NFR-04): Logs do not contain OTP codes or message bodies.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Module skeleton, registration, and SQLite setup | — | AC-09 |
| T2 | WhatsApp client lifecycle and QR pairing | T1 | AC-01, AC-02 |
| T3 | OTP storage, send, and verify | T1, T2 | AC-03, AC-04, AC-05 |
| T4 | Rate limiting | T3 | AC-05 |
| T5 | Bot command router and replies | T2 | AC-06 |
| T6 | Message log and status endpoint | T2, T5 | AC-06, AC-08 |
| T7 | Cleanup job for 24-hour retention | T3, T6 | AC-07 |
| T8 | Auth integration point | T3 | AC-03 |
| T9 | Tests, typecheck, and build | T1-T8 | AC-01-AC-10 |

## 10. Validation, rollout, and operations

- Backend tests: `go test ./internal/modules/whatsapp/... -count=1`.
- Typecheck: `bun run tsc`.
- Build: `CGO_ENABLED=0 go build ./...`.
- POC only. Do not use for production traffic until license, ToS, and operational risks are resolved.
- Monitor memory, disk, and reconnect count.

**Status gate:** This spec is `Draft`. Implementation must not start until a human approves it. Open questions OQ-1 through OQ-6 must be resolved or explicitly accepted before approval.