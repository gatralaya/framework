# Capacity Admission — Specification

**Status:** Approved
**Owner/approver:** Human approver
**Updated:** 2026-12-19
**Approved:** 2026-12-19 by human approver
**Related:** `internal/framework/core/app.go`, `internal/framework/core/config.go`, `internal/modules/auth/routes.go`, `internal/modules/auth/handler.go`, `internal/modules/auth/service.go`, `internal/modules/docs/content/{id,en}/deployment.md`, `docs/specs/scalling/gatra-project-scaling-capacity.md`

## 1. Problem and context

When the service cannot admit more users, an unauthenticated visitor currently
has no clear capacity-specific outcome. `GET /health/capacity` is authenticated
and reports runtime snapshots; it is not an admission decision. `GET /health`
reports control-database readiness only. Deployment documentation explicitly
warns that goroutine count is not a capacity limit. Login and OTP request/verify
routes are public; OTP verification creates an account when needed and creates
a session.

The baseline deployment profile for admission defaults is 2 vCPU, 1 GB RAM,
and a 20 GB data disk. Existing capacity-related configuration should be reused
where available; the scaling capacity document lists tenant resource limits.
There are currently no CPU, memory, or disk admission thresholds in
`internal/framework/core/config.go`. The scaling capacity document reports no
validated production capacity claim and says thresholds must be grounded in
SLOs and benchmarks.

The desired result is to refuse new admissions with a clear, distinct
capacity-full message while preserving access for users who already have a
valid signed-in session. Internal metrics must remain private, and capacity
refusal must not look like a generic application failure.

## 2. Goals and scope

- Detect full capacity using resource thresholds and exhausted bounded
  pool/handle limits.
- Reuse existing capacity-related configuration; add missing configuration
  and defaults appropriate to the baseline deployment profile.
- Prevent a new authenticated session from being established while full and
  tell the visitor why.
- Do not revoke existing sessions or block their ordinary authenticated use.
- Keep detailed capacity snapshots and metrics private.

Out of scope: changing capacity limits for performance optimization, exposing
capacity details publicly, or changing health/readiness semantics.

## 3. Requirements

### FR-01 [Must] Determine admission availability

The service must consider capacity full when a configured resource threshold
has been reached or a bounded pool/handle limit is exhausted. Existing
CPU, memory, disk, pool, and handle capacity-related configuration must be
reused where present; missing CPU, memory, or disk threshold configuration must
be added with defaults calibrated and validated for the baseline profile
(2 vCPU, 1 GB RAM, 20 GB data disk). An operator-supplied value must override
its default. Do not invent numeric thresholds in this specification. Defaults
are operational starting values, not a validated production capacity claim.

### FR-02 [Must] Refuse new authentication admission

While full, public OTP request and verification flows must refuse every attempt
to establish a new session, including sign-in to an existing account that has
no valid session. Verification must not create an account as a side effect of a
refused admission. The HTTP response must be `503` with stable code
`CAPACITY_FULL` and a clear localized message; it must include `Retry-After`
when a retry estimate is known. The login experience must clearly identify
capacity as the reason, rather than display a generic application error.

### FR-03 [Must] Preserve valid sessions

Entering the full state must not revoke valid sessions or deny otherwise
authorized authenticated requests solely because capacity is full.

### FR-04 [Must] Keep operational detail private

Public responses and login UI must not expose resource measurements, pool or
handle counts, thresholds, or other internal capacity metrics. Existing
authenticated operational endpoints remain the source of detailed snapshots.

### FR-05 [Must] Preserve normal behavior when capacity is available

When the service is not full, existing login and OTP behavior must remain
unchanged.

## 4. Decisions, assumptions, and risks

### Decisions recorded

- Full status uses a hybrid of configured resource thresholds and exhausted
  bounded pool/handle limits.
- The baseline profile for defaults is 2 vCPU, 1 GB RAM, and a 20 GB data disk.
- Reuse existing capacity-related configuration where present, add missing
  settings/defaults otherwise, and let deployment-supplied values override
  defaults. The gate must remain usable with its defaults.
- Every attempt to establish a new session is denied while full, including
  sign-in to an existing account without a valid session. Valid signed-in
  sessions remain usable.
- Capacity refusal uses HTTP `503`, stable code `CAPACITY_FULL`, a clear
  localized message, and `Retry-After` when an estimate is known.
- Internal metrics remain private; capacity refusal is distinct from a generic
  application error.

### Operational calibration boundary

The defaults must be calibrated and validated for the baseline profile before
implementation is considered complete. They must not be described as a
production capacity guarantee: the scaling capacity document reports no
validated production capacity claim, and any such claim requires SLO-grounded
benchmark evidence.

### Assumptions

- “Admission” means establishing a new authenticated session through the
  existing public OTP flow. The current verify operation may create an account
  or sign in an existing account.
- When a request is refused, the user-facing message can be localized through
  the application's existing language handling.

## 5. Acceptance criteria

### AC-01 (covers FR-01)

Given a deployment uses the baseline profile, when CPU, memory, disk, pool, or
handle capacity-related settings already exist, then they are reused; when a
CPU, memory, or disk threshold setting is missing, a default is supplied and
validated for that profile. Given an operator supplies a value, then it
overrides the default. With active settings, when any configured resource
threshold is reached or a bounded pool/handle limit is exhausted, new
authentication admissions are classified as full; when neither condition
holds, they are not classified as full.

### AC-02 (covers FR-01)

Given the defaults have been calibrated and validated for the 2-vCPU, 1-GB-RAM,
20-GB-data-disk baseline, when they are documented or reported, then they are
identified as operational defaults and not as a validated production capacity
claim. A production capacity claim requires separate SLO-grounded benchmark
evidence.

### AC-03 (covers FR-02)

Given capacity is full, when an unauthenticated visitor requests an OTP or
verifies an OTP for a new or existing account without a valid session, then no
new session is established; a refused verification does not create an
account; and the visitor receives HTTP `503`, code `CAPACITY_FULL`, and a
clear localized capacity-specific message. The response includes
`Retry-After` when a retry estimate is known.

### AC-04 (covers FR-03)

Given a user has a valid session before capacity becomes full, when that user
makes an otherwise authorized authenticated request, then the request is not
rejected solely due to the full state and the session is not revoked.

### AC-05 (covers FR-04)

Given capacity is full, when a public login or OTP response is inspected, then
it contains no internal resource measurements, thresholds, pool counts, or
handle counts.

### AC-06 (covers FR-05)

Given capacity is available, when a visitor completes the existing OTP login
flow, then the existing successful behavior is preserved.

## 6. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Calibrate and validate missing threshold defaults for the 2-vCPU, 1-GB-RAM, 20-GB-data-disk baseline; reuse existing capacity-related config and preserve operator overrides. | — | AC-01, AC-02 |
| T2 | Define and apply the hybrid admission decision to public OTP request and verification flows. | T1 | AC-01, AC-03 |
| T3 | Return the agreed 503 contract and localized refusal without exposing internal metrics. | T2 | AC-03, AC-05 |
| T4 | Verify existing authenticated access and normal login behavior remain intact. | T2 | AC-04, AC-06 |

## 7. Validation and rollout

Calibrate defaults against the baseline profile using agreed SLOs and
representative benchmarks; record validation evidence and keep it distinct
from capacity claims. Add focused tests for existing-setting reuse and
override, added defaults, each full-state trigger, refusal before OTP/session
or account creation, the HTTP 503 response contract and conditional
`Retry-After`, preservation of an existing signed-in session, privacy of
public responses, and successful login when capacity is available.
