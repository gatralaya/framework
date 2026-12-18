# Complete New-User Demo Seed — Specification

**Status:** Approved
**Owner/approver:** Requestor
**Approved:** 2026-12-18
**Updated:** 2026-12-18
**Related:** [Workspace and sprint behavior](../workspaces-sprints/spec.md), [Workspace Insights](../workspace-insights/spec.md), [Burndown/Burnup](../sprint-burndown-burnup/spec.md), [Sprint Velocity](../sprint-velocity/spec.md), [Private app UI](../private-app-ui/spec.md), [Workspace usage](../workspace-usage/spec.md)

## 1. Problem and verified context

A new account currently has useful starter tasks and sprints, but not every
private page has representative data. In particular, reports may have no
historical projections, Plan depends on task/sprint dates, and Usage must not
mistake fabricated activity for actual billing. This makes first use look
incomplete and prevents a new user from safely exploring the product.

Verified in this checkout:

- Signup provisioning in [`auth/service.go`](../../../internal/modules/auth/service.go)
  creates/reuses an account, opens its tenant, ensures task collections, seeds
  starter sprints, seeds tasks with status history, invokes the billing
  provisioned hook, then marks provisioning complete. Failed/incomplete
  provisioning can be retried; completed provisioning returns without reseeding.
- [`workspaces/repository.go`](../../../internal/modules/workspaces/repository.go)
  creates or returns one owner-only `Personal` workspace transactionally.
  `SeedStarterSprints` ensures that workspace before inserting five seeded
  sprints. The current sprint seed dates begin on the account creation date and
  continue weekly into the future.
- [`tasks/repository.go`](../../../internal/modules/tasks/repository.go) and
  [`tasks/starter_test.go`](../../../internal/modules/tasks/starter_test.go)
  define the current starter cohort: 20 active tasks (14 Todo, 4 In Progress,
  2 Done), 3 archived Done tasks, and status-history seeding. Tests verify
  idempotency, preservation of a separately created task, no duplicate
  projection contributions, and seeded activity in Insights.
- The approved [Workspace Insights spec](../workspace-insights/spec.md)
  requires synthetic starter status events for all new accounts, delivery
  through the normal outbox/consumer, no backfill for existing accounts, and a
  disclosure when a report includes synthetic starter activity.
- Burndown/Burnup and Velocity read sprint-chart projections; Velocity reports
  `null` rather than inventing values when history or a future reference date
  is unavailable ([approved chart specs](../sprint-burndown-burnup/spec.md),
  [Velocity spec](../sprint-velocity/spec.md)).
- Plan is a private page whose data comes from the user's tasks/sprints.
  Usage displays the real account balance and workspace charge aggregates;
  billing separately applies a configurable one-time initial grant (default
  100,000 tokens). No user demo-usage seed exists. Admin is a privileged
  control-plane module, not a normal user's tenant data source
  ([`plan/module.go`](../../../internal/modules/plan/module.go),
  [`private/billing/module.go`](../../../internal/private/billing/module.go),
  [`private/usage/handler.go`](../../../internal/private/usage/handler.go),
  [`private/admin/module.go`](../../../internal/private/admin/module.go)).
- The authenticated pages share the App SPA and keep their domain ownership,
  routes, and access controls per the approved [private-app UI contract](../private-app-ui/spec.md).

## 2. Goals and success measures

- Every private page a newly registered account is authorized to see has
  realistic, safe, clearly identified example data on first use.
- Tasks, Sprints, Plan, Insights Overview, Velocity, and Burndown/Burnup all
  show data derived from the same tenant's seeded workspace, tasks, sprint
  assignments, status history, and normal projections.
- Usage remains financially truthful while providing a safe way to explore
  representative usage information.
- Provisioning retry or reseeding never duplicates data, crosses tenant
  boundaries, or overwrites user changes.

Success is observable after a production-like signup: the user's eligible
pages render non-empty example data; report values agree with the corresponding
task events/projections; the data is identified as synthetic; and the actual
billing balance and ledger are unchanged by demo seeding.

## 3. Scope and non-goals

### In scope

- The first-account provisioning path, covering all currently registered
  private user modules/pages: Workspaces, Tasks (Board/List/Archive), Sprints,
  Plan, Insights Overview, Burndown/Burnup, Velocity, and Usage when that
  module is installed and visible to the account.
- Synthetic data in the new user's personal workspace, including realistic
  sprint dates, task states/assignments, subtasks, status history, and the
  resulting report projections.
- A separately identified, non-billable Usage example so the Usage page can
  demonstrate representative usage without fabricating account charges.
- Seed provenance, idempotency, user-edit preservation, projection freshness,
  disclosure, tests, and rollout.

### Non-goals

- Seeding or backfilling existing completed accounts, importing external or
  real customer data, or using real email addresses or identities as sample
  content.
- Creating fake users, workspace members, invitations, shared workspaces, or
  enabling access to modules/operations the account is not authorized to use.
- Granting Admin/Operator permissions or writing synthetic records into Admin,
  global billing configuration, real grant/charge ledgers, balances, or
  billable workspace usage totals.
- Changing APIs, report definitions, workspace/task permissions, private-page
  routing, or the approved one-SPA/private-module ownership boundary.

## 4. Actors and workflow

- **New account owner:** completes signup, then explores the private pages
  currently available to that account.
- **Provisioner:** initializes the tenant and its initial synthetic dataset as
  part of account provisioning; on failure it resumes only incomplete work.
- **Projection consumers:** process seeded status events through the same
  durable outbox and projection paths used for real task changes.
- **Workspace/report services:** read only the tenant and workspace selected
  under existing authorization rules.

The onboarding path creates the personal workspace and seed dataset before
marking provisioning complete. A report may briefly show its existing
freshness/pending state while asynchronous projections catch up; it must not
present missing projections as genuine zeros.

## 5. Requirements

### FR-01 [Must] Seed only new-account onboarding

The system must apply this seed to each newly created account in development
and production-like environments, without a development-only flag. It must not
run as an application-startup backfill or change data for an account whose
provisioning is already complete. An incomplete signup may resume the same
seed safely after failure.

### FR-02 [Must] Provide representative core workspace data

The seed must ensure one owner-only personal workspace and populate it with
the current starter cohort unless a separately approved seed revision changes
that baseline: five sprints, 20 active tasks (14 Todo, 4 In Progress, 2 Done),
and 3 archived Done tasks. Tasks must include realistic dates, sprint
assignments, and existing parent/subtask relationships where supported.

Sprint dates and seeded status-event timestamps must be deterministic relative
to account creation and cover at least two completed sprints plus one current
sprint. This replaces the current all-forward signup sprint schedule for new
accounts so a trend and an in-progress chart can be explored at signup. No
future event may be represented as already completed.

### FR-03 [Must] Populate pages from canonical tenant records

Workspaces, Tasks, Sprints, and Plan must read the seeded personal workspace,
tasks, and sprints through their normal services. Plan must show the seeded
task schedule; it must not receive a separate fabricated Gantt dataset.
Workspaces must not invent collaborators or invitations.

### FR-04 [Must] Build report data through real history and projections

Seeded task transitions must create the same persistent status events/outbox
records as real transitions. The existing consumers must produce the normal
Insights and sprint-chart projections; the seed must not write canned report
responses or bypass projection logic. After projection catch-up:

- The default Insights period must contain nonzero synthetic activity and
  available history.
- Burndown/Burnup for the seeded current or completed sprint must show its
  actual projected daily series.
- Velocity must show available values for the completed seeded sprints, and
  must preserve the approved `null`/not-yet-due semantics for any future sprint.

Projection delays and unavailable history must continue to be shown honestly.

### FR-05 [Must] Identify synthetic provenance and disclose it

Every seeded record/event contributing to a report must be identifiable as
synthetic starter activity without exposing private task content in aggregate
responses. Insights must retain its approved persistent disclosure when the
selected period includes starter activity. Burndown/Burnup and Velocity must
likewise make clear when their displayed values include seeded sample
activity. Disclosure must disappear only when the displayed period/data no
longer includes that activity.

### FR-06 [Must] Be idempotent and preserve user changes

Each seed object/event must have stable, tenant-scoped identity/provenance.
Retries may complete missing seed work after a partial failure, but must not
duplicate records, status events, or projection contributions. A retry or
later seed-version change must not reset, rename, reassign, move, archive,
delete, or recreate a starter record that the user edited or deleted. Existing
non-seed user data must remain unchanged.

### FR-07 [Must] Keep all seed data tenant-isolated

Workspace-owned seed records must belong only to the new account's canonical
personal workspace and tenant. Every list, report, and projection read remains
subject to existing workspace membership and tenant checks. A user must never
receive another account's starter data or projections.

### FR-08 [Must] Keep Usage examples separate from real billing

Usage must continue to show the actual configured initial grant, balance,
charges, and workspace aggregates from the billing service. To make the page
explorable, it must also provide a clearly separated, localized synthetic
usage example for the new account's personal workspace. The example must be
explicitly labeled as non-billable sample data and must not be written to or
included in real balances, grants, charges, account totals, or workspace usage
aggregates. Normal signup seeding must not decrement the initial balance.

### FR-09 [Must] Preserve authorization and privileged module boundaries

Seed coverage must not change menu visibility, roles, permissions, or private
API authorization. A normal new account must not gain Admin access. The
platform Admin control plane and its real global configuration must not be
seeded or modified; any already-authorized operator continues to see only
real control-plane data.

### FR-10 [Must] Support the existing locales and UI states

User-facing labels and synthetic-data disclosures must use the active supported
locale (`id` or `en`). Pages must preserve their existing loading, error,
empty, and projection-freshness behavior; a failed seed or report request must
not appear as a successful populated report.

### NFR-01 [Must] Use only safe synthetic content

Seed content must be fictional and created for this product. It must not
contain real personal data, credentials, confidential information, copied
external data, imported third-party records, or outbound references to external
services. The account identifier may be used only as the tenant/ownership key,
not as visible sample content.

### NFR-02 [Must] Protect real financial records

Usage sample data must be structurally and observably separate from the
financial ledger. Signup and retry tests must prove that sample data cannot
alter the account's real balance or charge totals.

## 6. Data, interfaces, and constraints

- Existing private URLs, APIs, report definitions, tenant selection, session
  checks, and module ownership remain unchanged.
- Canonical demo task/sprint/workspace records are tenant data. Status events
  and Insights/sprint-chart projections must use their established event and
  projection contracts.
- Usage's actual balance and charge aggregates are account/control-plane
  billing data; the separate sample example is presentation-only and excluded
  from those contracts.
- The default personal workspace is the only generated workspace. Fake
  identities, memberships, invitations, and Admin configuration are prohibited.
- This spec changes the approved new-account sprint-date baseline to include
  completed and current history; approval must be accompanied by a compatible
  update to the signup-seed clauses in
  [Workspace and sprint behavior](../workspaces-sprints/spec.md).

## 7. Decisions, assumptions, and risks

### User-specified constraints

- Coverage includes all private pages visible to a new account, including
  Tasks, Sprints, Workspaces, Insights, Velocity, Burndown/Burnup, Usage, Plan,
  and other eligible private modules.
- Data is synthetic, idempotent, isolated to the account, and must preserve
  user edits. Reporting data must come from real status/history/projection
  paths. No sensitive or external data may be used.

### Decisions proposed for this approval

- Generate a history-ready timeline with at least two completed sprints and
  one current sprint rather than leaving all signup sprints in the future.
- Keep synthetic Usage examples visibly separate from real billing data; do
  not create fake grant/charge ledger entries or decrement the user's actual
  initial balance.
- Treat Admin as an authorization-gated control plane, not a tenant demo page;
  never grant a new user privileges to satisfy page coverage.
- Seed only accounts completing new-account provisioning; do not backfill
  already-completed accounts.

### Risks and mitigations

- **Seed retry overwrites a user's starter edits:** stable provenance and
  preservation tests in FR-06; never treat current seed values as authority
  after first creation.
- **Charts appear to claim real productivity:** provenance and persistent
  disclosure in FR-05; test both inclusion and exclusion periods.
- **Synthetic usage affects billing:** separate presentation-only data and
  balance/ledger invariants in FR-08/NFR-02.
- **Asynchronous projections appear empty at first load:** retain pending and
  freshness states, then verify reports after consumer catch-up.
- **Tenant selector or event ownership is wrong:** test two simultaneous
  accounts and prove no cross-tenant reads or projection contributions.

No material product question is left implicit; the decisions proposed above
require explicit human approval before implementation.

## 8. Acceptance criteria

### AC-01 (covers FR-01, FR-02, FR-03)

Given a newly registered account in a production-like run with development
flags disabled, when provisioning completes, then its personal workspace
contains the five-sprint, 20-active-task, 3-archived-task baseline with
14/4/2 active status distribution, at least two completed sprints and one
current sprint, and the eligible Workspaces, Tasks, Sprints, and Plan pages
render those same records.

### AC-02 (covers FR-04, FR-05, FR-10)

Given the seed status outbox has been processed, when the account opens
Insights Overview, Velocity, and Burndown/Burnup, then the default Insights
period has available nonzero activity, completed seeded sprints have
projection-backed velocity values, and the selected current/completed sprint
has projection-backed chart data; all values match the underlying projections
and each report identifies included synthetic activity. A future sprint or
missing history is shown as unavailable, not as a fabricated value or zero.

### AC-03 (covers FR-05)

Given a report period includes a seeded status event, when it is rendered, then
the localized synthetic-data disclosure is visible. Given the selected
period/data excludes all seeded activity, then the disclosure is absent.
Projection-pending state remains distinct from report success.

### AC-04 (covers FR-06)

Given onboarding fails after any seed step and is retried, when provisioning
completes, then no duplicate seed records, outbox events, or projection
contributions exist. Given a user has edited or deleted a seeded task or
sprint, when a retry or seed-version update runs, then that edit/deletion and
all unrelated user data remain unchanged.

### AC-05 (covers FR-07)

Given two new accounts are provisioned with overlapping seed content, when
either account queries workspace pages or reports, then every returned
workspace, task, sprint, event, and projection belongs only to that account's
tenant; membership checks remain effective.

### AC-06 (covers FR-08, NFR-02)

Given a new account has completed signup seeding, when its Usage page loads,
then the real configured grant and actual balance/charge values are unchanged
by the sample; a distinct localized sample-usage example is labeled
non-billable and is excluded from all real balance, ledger, and aggregate
responses.

### AC-07 (covers FR-09)

Given an ordinary new account, when its menu and private routes are evaluated,
then it receives no Admin privilege or control-plane data; given an authorized
operator, then Admin shows real configuration only and no synthetic records.

### AC-08 (covers FR-10, NFR-01)

Given either supported locale, when any eligible page displays seeded data,
then labels and disclosures use that locale and existing error/empty/loading
semantics remain intact. Inspection of seed payloads and network activity finds
no sensitive/external content or external data requests.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Inventory eligible private pages, current seed identities, report defaults, tenant ownership, and authorization boundaries; update the signup seed contract in the workspace/sprints spec. | — | AC-01, AC-05, AC-07 |
| T2 | Extend signup seed generation to a deterministic history-ready sprint/task timeline while retaining current starter baseline and preserving edited/deleted records across retries. | T1 | AC-01, AC-04 |
| T3 | Ensure seeded status events flow through normal outbox consumers and produce truthful Insights and sprint-chart projections with provenance/disclosures. | T2 | AC-02, AC-03 |
| T4 | Verify Workspace, Tasks, Sprints, and Plan render canonical seeded data; add a separate non-billable Usage example without changing financial records or authorization. | T1, T2 | AC-01, AC-06, AC-07 |
| T5 | Add integration/E2E coverage for signup in production-like mode, retry/partial failure, two-tenant isolation, report catch-up/disclosure, billing invariants, role boundaries, and both locales. | T2, T3, T4 | AC-01–AC-08 |
| T6 | Run targeted module tests plus the cross-module signup/report/browser validation; document the user-visible sample-data behavior and operational recovery. | T5 | AC-01–AC-08 |

## 10. Validation, rollout, and operations

After approval, validation must include:

- Signup/provisioning integration tests with development flags disabled, plus
  an induced partial failure and retry.
- Repository/service tests proving seed idempotency, stable provenance,
  preserved user edits/deletions, no duplicate events, and no existing-account
  backfill.
- End-to-end page checks for Workspaces, Tasks (including Archive), Sprints,
  Plan, Insights Overview, Velocity, Burndown/Burnup, and Usage wherever the
  module is installed and visible.
- Projection tests that compare report values with underlying status and
  sprint-chart projections, test pending/freshness behavior, and verify
  disclosure inclusion/exclusion in both locales.
- Two-tenant isolation tests and Usage ledger/balance invariants; verify that
  the initial grant follows existing configured billing behavior and that
  sample usage adds no charge.
- Authorization checks proving the seed does not expose Admin or alter
  operator permissions; content review confirming all seed text is fictional
  and contains no sensitive/external material.

Rollout applies only to newly created accounts and incomplete provisioning
retries; there is no migration or backfill for completed accounts. No API or
URL migration is expected. Monitor provisioning failures/retries and projection
consumer lag. On retry, complete only missing seed work without replacing
user-owned state. The Usage sample remains presentation-only and must never be
promoted into billing data by a worker or migration.

**Approval gate:** This spec is Approved by the requestor on 2026-12-18.
Implementation proceeds only through the approved task backlog.
