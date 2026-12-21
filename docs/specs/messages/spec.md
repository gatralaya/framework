# Messages — Specification

**Status:** Approved
**Owner/approver:** (to be assigned)
**Updated:** 2026-12-21
**Related:** `internal/framework/collectionstore`, `internal/framework/core/tenant_database.go`, `internal/modules/tasks`

## 1. Problem and context

Users need to send a message to another user. The sender keeps a record of sent messages in their own tenant database. The recipient keeps a record of received messages in their own tenant database. The sender must be able to see whether a recipient has read the message.

Current code has no messaging module. Tenant storage is per user (`TenantDatabaseResolver`), while user identity and email lookup use the control database `users` collection.

## 2. Goals and success measures

- A signed-in user can send a text message to another existing user.
- The sender can list sent messages and see read status (`unread`/`read`) and read time.
- The recipient can list received messages and mark one as read.
- Read status is reflected in the sender's sent record.
- Data is stored in each user's own tenant database, as required.
- Cross-tenant delivery and read-receipt updates are retried safely if a tenant database is unavailable.

## 3. Scope and non-goals

In scope:
- Direct user-to-user text messages.
- Sent and received message lists with pagination.
- Read receipts.
- Basic validation and authorization.

Non-goals:
- Group conversations or threads.
- Attachments or rich content.
- Real-time push/WebSocket delivery.
- Email/SMS/push notifications.
- Message editing or recall.
- Spam/rate-limit policy beyond basic validation.

## 4. Actors and workflows

Actors:
- Sender: authenticated user who sends a message.
- Recipient: authenticated user who receives and reads a message.
- System: performs cross-tenant writes using tenant database access.

Workflows:
1. Send:
   - Sender submits recipient (user ID or email) and body.
   - System validates recipient exists.
   - System inserts a sent record in sender tenant DB with status `pending`.
   - System enqueues an async delivery job.
   - The API returns immediately with the sent record.
   - A worker opens recipient tenant DB and inserts the received record with the same message ID.
   - The worker updates the sender sent record to `delivered`.
   - If delivery fails, the job is retried; after the configured limit the record is marked `failed`.
2. Receive and read:
   - Recipient lists received messages.
   - Recipient marks a message as read.
   - System updates the received record with `read_at`.
   - System enqueues an async read-receipt job.
   - A worker opens sender tenant DB and updates the matching sent record with `read_at`.
   - If the worker fails, the job is retried.
3. Retry:
   - All cross-tenant work runs through jobs.
   - Jobs must be idempotent and safe to retry.

## 5. Requirements

### FR-01 [Must]
The system must allow an authenticated sender to send a text message to an existing recipient identified by user ID or email.

### FR-02 [Must]
The sender's tenant database must store a sent message record with recipient identity, body, sent time, delivery status, and read status.

### FR-03 [Must]
The recipient's tenant database must store a received message record with sender identity, body, received time, and read time.

### FR-04 [Must]
Both records for one message must share the same message ID.

### FR-05 [Must]
The recipient must be able to mark a received message as read.

### FR-06 [Must]
After a message is marked read, the sender's sent record must show read status and read time.

### FR-07 [Must]
A user must only read or list messages stored in their own tenant database.

### FR-08 [Must]
The system must perform cross-tenant delivery and read-receipt updates through async jobs.

### FR-09 [Should]
The system must retry failed jobs with a bounded number of attempts.

### FR-10 [Should]
Sent and received lists must support pagination and ordering by time.

### FR-11 [Must]
A mark-read request for a message that has not been delivered yet must be queued and applied after the received record exists.

### FR-12 [Should]
A sender must be able to retry a message with status `failed`.

### FR-13 [Should]
The system should enforce a maximum message body length.



### NFR-01 [Must]
Cross-tenant writes must not expose one user's tenant database handle to another user's request.

### NFR-02 [Should]
Delivery and read-receipt retries must be idempotent.

### NFR-03 [Must]
Delivery and read-receipt status may be eventually consistent; the API must expose current status.

### NFR-04 [Must]
Tenant database handles must be released on every code path, including errors.

### NFR-05 [Should]
Cross-tenant jobs must not crash the worker when the target user or record no longer exists; they must record a failed or skipped result.

## 6. Data, interfaces, and constraints

Storage:
- Use `collectionstore` collections in each tenant database.
- Control database `users` collection is used for recipient lookup and display email.

Proposed collections (per tenant DB):
- `message_sent`
  - `recipient_user_id` (text, required, indexed)
  - `recipient_email` (text)
  - `body` (text, required)
  - `sent_at` (text, required, indexed)
  - `delivery_status` (text, required, indexed) values: `pending`, `delivered`, `failed`
  - `read_at` (text, nullable, indexed)
- `message_received`
  - `sender_user_id` (text, required, indexed)
  - `sender_email` (text)
  - `body` (text, required)
  - `received_at` (text, required, indexed)
  - `read_at` (text, nullable, indexed)

Cross-tenant access:
- Delivery and read-receipt writes run in background jobs.
- A job opens the target tenant DB with `TenantDatabaseResolver.Open(userID)`.
- Handles must be released after use.
- Jobs must check existing records by message ID before inserting, so retries do not create duplicates.

Module integration:
- Module name: `messages`.
- Registered through `init()` and `framework.RegisterModule`.
- Mounted under `/{username}` like tasks, using tenant-aware handler.
- Control DB used for user lookup.

## 7. Decisions, assumptions, risks, and open questions

Decisions needed:
1. Whether a failed recipient insert should mark the sent record `failed` or keep it `pending`.
2. Whether recipient deletion of a received message should notify the sender.
3. Whether rate limiting or spam protection is required in the first release.
4. Maximum message body length and retention period.
5. Behavior when sender or recipient account is deleted.
3. Whether recipient deletion of a received message should notify the sender.
4. Whether messages need subject/title in addition to body.
5. Whether read receipts are optional per sender (privacy setting).

Assumptions:
- Recipient must already exist in control `users`.
- Message body is plain text.
- Jobs are registered during module registration.
- Message ID is generated by the sender and used as the document ID in both databases.
- First release has no attachments or threads.

Risks:
- Cross-tenant writes can partially succeed; retry/idempotency must be designed carefully.
- Tenant DB availability and locking can delay delivery.
- Read-receipt updates to sender DB may fail and need durable retry.
- Account deletion can leave jobs pointing to missing tenant databases.
- Email changes can make stored sender or recipient email stale.

## 8. Acceptance criteria

- AC-01 (covers FR-01, FR-02, FR-04, FR-08): Given two existing users, when sender sends a message, then sender tenant DB has a sent record with status `pending` and the API returns immediately.
- AC-02 (covers FR-05, FR-06): Given an unread received message, when recipient marks it read, then recipient record has read time and sender sent record has the same read time.
- AC-03 (covers FR-07, NFR-01): Given user A, when user A requests messages, then only records from A's tenant DB are returned.
- AC-04 (covers FR-08, FR-09, NFR-02, NFR-03): Given a temporary recipient DB failure during send, when the job retries, then delivery completes without duplicate received records and the sent record becomes `delivered`.
- AC-05 (covers FR-10): Given more messages than one page, when listing, then results are paginated and ordered by time.
- AC-06 (covers FR-03, FR-05, FR-06): Given a delivered message, when the recipient marks it read, then the received record has `read_at` and the sender sent record later shows the same `read_at`.
- AC-07 (covers FR-11): Given a mark-read request before delivery finishes, when delivery later completes, then the received record is created with `read_at` already set.
- AC-08 (covers FR-12, NFR-05): Given a failed delivery job, when the sender retries, then the job runs again without creating a duplicate received record.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Create `messages` module skeleton, collections, and repository | — | AC-01 |
| T2 | Implement send API and async delivery job | T1 | AC-01, AC-04 |
| T3 | Implement received list and mark-read API | T1 | AC-02, AC-06 |
| T4 | Implement async read-receipt job | T3 | AC-06 |
| T5 | Add retry and idempotency handling | T2, T4 | AC-04 |
| T6 | Add handler, routes, UI, tests, and E2E | T1-T5 | AC-01-AC-08 |

## 10. Validation, rollout, and operations

- Backend tests: `go test ./internal/modules/messages/... -count=1`.
- Cross-tenant behavior should be covered by integration tests using tenant fixtures.
- E2E should verify send and read receipt between two signed-in users.
- No data migration is required for first release.