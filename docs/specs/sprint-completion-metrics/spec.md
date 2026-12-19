# Three Sprint Commitment Metrics — Specification

**Status:** Approved
**Owner/approver:** Pemilik permintaan
**Approved:** 2026-12-19
**Updated:** 2026-12-19
**Related:** [Sprint Completion](../sprint-completion-rate/spec.md), [Burndown / Burnup](../sprint-burndown-burnup/spec.md), [Sprint Management](../workspaces-sprints/spec.md), [Sprint Completion implementation](../../../internal/modules/insights/sprint_completion_service.go)

## 1. Problem and context

Anggota workspace dapat melihat completion percentage pada halaman **Sprint Completion**, tetapi metrik tersebut hanya membandingkan task selesai dengan scope pada tanggal acuan. Halaman belum menunjukkan apakah sprint memenuhi komitmen awal, seberapa banyak scope berubah selama sprint, dan berapa task komitmen awal yang masih terbawa.

Fakta terverifikasi:
- Sprint memiliki nama serta tanggal mulai dan selesai opsional, tanpa status/lifecycle sprint.
- Task adalah record dengan `sprint_id`, status selesai, archive state, dan optional `parent_task_id`; subtask adalah task record tersendiri.
- Sprint Completion saat ini berada di existing Insights group, menggunakan satu route `/insights/sprint-completion`, satu endpoint workspace-scoped, dan tidak menyediakan menu baru.
- Proyeksi sprint harian menyimpan `completed` dan `total_scope` per UTC date serta event transit membership dan status; data sebelum pencatatan/proyeksi tidak dapat direkonstruksi andal.
- Story point dan estimasi tidak tersedia sebagai satuan produktivitas.

## 2. Goals and scope

Laporan harus menambah tiga metrik pada halaman **Sprint Completion** yang sama:
1. **Commitment reliability:** proporsi scope komitmen awal yang selesai pada akhir sprint.
2. **Scope additions/removals:** jumlah record task masuk dan keluar scope selama sprint.
3. **Carryover:** jumlah record task dari scope komitmen awal yang masih belum selesai pada akhir sprint.

Semua metrik memakai satuan task record, termasuk subtask; tidak memakai story point atau estimasi.

### Non-goals
- Memindahkan halaman ke module baru atau menambah menu/route/menu item.
- Mengubah formula completion rate yang sudah disetujui.
- Menilai individu, capacity, forecast, atau status/lifecycle sprint.
- Rekonstruksi/backfill lengkap sebelum history proyeksi tersedia.

## 3. Actors and workflow

**Anggota workspace** membuka **Tasks > Insights > Sprint Completion**, memilih workspace, lalu melihat completion existing beserta tiga metrik baru untuk setiap sprint dalam urutan kronologis. UI harus menjelaskan metrik `null/unavailable`, history limitation, data tertunda, loading, empty, dan error.

## 4. Requirements

### FR-01 [Must] Preserve existing completion scope

Halaman dan endpoint existing harus mempertahankan completion point, otorisasi, tenant isolation, tanggal acuan, `completed`, `total_scope`, `completion_rate`, freshness, dan state `null` yang sudah disetujui pada Sprint Completion. Tidak boleh menambah menu baru atau route kanonik baru.

### FR-02 [Must] Define task record unit

Setiap numerator dan denominator dari tiga metrik baru harus menghitung task record workspace/sprint yang valid. Parent dan subtask dihitung sebagai record terpisah. Backlog task, task workspace lain, dan story point tidak dihitung.

### FR-03 [Must] Commitment reliability formula

Untuk sprint dengan `start_date` dan `end_date` yang valid serta history yang mencakup kedua boundary:

- `initial_scope`: distinct task records dalam sprint pada akhir tanggal bucket `start_date`.
- `completed_initial`: task dari `initial_scope` yang selesai pada atau sebelum akhir tanggal bucket `end_date`.
- `commitment_reliability = completed_initial / initial_scope * 100`.

Jika `initial_scope = 0`, hasil `null` dan UI menyatakan scope awal kosong. Jika history tidak mencakup baseline awal atau end boundary, hasil `null`, bukan 0%. Nilai tambahan harus tetap berupa angka 0–100 jika tersedia.

### FR-04 [Must] Scope additions and removals formula

For a valid interval `[start_date, end_date]`, scope changes are derived only from task sprint-membership transitions in UTC:

- `scope_additions`: count of transitions whose after-state belongs to the target sprint and whose before-state did not.
- `scope_removals`: count of transitions whose before-state belongs to the target sprint and whose after-state did not.

Creation in a sprint is an addition; assignment from backlog is an addition; move from one sprint to another is a removal from the old sprint and an addition to the new sprint. Archive/delete semantics must remain consistent with the existing burndown/burnup projection: deletion removes scope; archive of a completed task does not remove existing completed scope; archive of unfinished work is not a normal existing state. Moving a task back and forth counts as separate transitions.

When start/end history or freshness is unavailable for the interval, additions/removals must be `null`; partial history must not be presented as complete. A value of zero is valid only when history covers the full interval and no qualifying transition occurred.

### FR-05 [Must] Carryover formula

Untuk sprint dengan start/end boundaries yang valid dan history lengkap:

- `carryover = count(initial_scope task records that are unfinished at the end of end_date)`.

Task in `initial_scope` yang selesai pada atau sebelum end boundary tidak carryover. Task dari scope yang ditambahkan selama sprint tidak menjadi komitmen awal dan tidak dihitung carryover. Jika task initial selesai kemudian dibuka kembali sebelum end boundary, ia dianggap unfinished pada end boundary. Jika initial history/end history tidak tersedia, carryover `null`.

### FR-06 [Must] Date and lifecycle boundaries

Sprint status/lifecycle tidak boleh ditambahkan. Tanggal adalah satu-satunya
reference boundary. Metrik baru memerlukan `start_date` dan `end_date` yang
valid; jika salah satunya tidak tersedia, metrik yang memerlukan boundary
tersebut harus `null`.

- `start_date` adalah start boundary; jangan menebak baseline dari tanggal lain.
- `end_date` adalah end boundary. Sprint tanpa `end_date` tidak boleh diberi
  carryover/reliability/scope-change seolah-olah telah selesai.
- Existing completion-rate behavior for a sprint without `end_date` remains unchanged: it uses current UTC report date.

### FR-07 [Must] Data availability and freshness

Jika history starts after a required boundary, or required projection/daily snapshot is absent, metric value(s) must be `null` and UI must distinguish future date, incomplete/partial history, and available zero. API must not imply zero for unavailable data.

The report must continue to expose `history_available`, `history_available_from`, `projection_updated_at`, and `projection_delayed` per point. New metric fields must also indicate whether each field is unavailable due to future boundary or history gap. A projection delay must mark report metrics as potentially delayed rather than silently treating incomplete values as complete.

No automatic backfill is allowed before projection history becomes available.

### FR-08 [Must] API/UI behavior

The existing private `GET /api/insights/sprint-completion?workspace_id=...` response must be extended in-place with the three metrics for each sprint. The endpoint remains private and workspace authorization remains unchanged. It must contain only aggregates and dates, not task titles/content or task ID lists.

Recommended shape for each point:

- `initial_scope`
- `commitment_reliability`
- `scope_additions`
- `scope_removals`
- `carryover`
- availability/status metadata if needed to distinguish future, partial history, or empty initial scope

The existing `unit = "tasks"` and chronological point order remain unchanged. UI must render the existing completion chart/table and add the three metrics beside it in text and in an equivalent textual table. The UI must use Indonesian/English catalogs and must not rely on color alone.

### FR-09 [Must] Localization and manual impact

Semua label, formula title, status, legend, empty/error text, dan freshnes prose baru memakai catalogue bilingual existing. `internal/modules/insights/manual/id/manual.md` dan `.../en/manual.md` harus diperbarui dalam satu change untuk menjelaskan completion existing dan ketiga metrik baru, satuan task record, availability limitation, dan `no end_date` behavior. Existing navigation/manual panel remains under Insights.

### FR-10 [Must] Authorization and isolation

New metric calculations must only read data from the selected workspace and active-member tenant boundary. The API must return 404/forbidden consistently with existing Insights authorization for unauthorized/non-member workspaces.

## 5. Data and interface constraints

- Existing Sprint models and task sprint-membership events remain sources of truth.
- Existing daily projections provide aggregate counts but do not preserve task IDs or additions/removals separately.
- Implementation may require a sprint-boundary scope snapshot/projection and/or processing of durable sprint-membership transition events. It must remain idempotent and asynchronous where applicable.
- Reuse existing task/sprint projection and outbox infrastructure; do not rescan the full event history synchronously for normal report reads.
- No schema/UI change to the Sprints module is required.

## 6. Decisions, assumptions, risks, and open questions

### Approved decisions
- Approval of this specification and metric definitions (2026-12-19).
- Preserve existing Sprint Completion page, route, endpoint, unit, and completion formula.
- No menu addition or new module.
- Task records, including subtasks, are the unit.
- No story points or estimates.
- Completion rate and carryover use UTC dates.
- Scope changes follow sprint-membership transitions.
- Carryover includes every task in the initial scope that remains unfinished at
  the end boundary, even if it was moved out of the sprint during the interval.
- If `start_date` or `end_date` is missing, metrics requiring that boundary are
  unavailable; existing completion-rate behavior for missing `end_date` is
  unchanged.

### Risk

New values may be confused with existing completion percentage or may appear as false zero. Mitigation: explicit metric names, formulas, status text, `null` values, and no backfill claims.

## 7. Acceptance criteria

### AC-01 (FR-01, FR-10)

Given an active workspace member requests the existing completion endpoint, when the endpoint returns, then existing completion fields remain valid and three metric fields are present per sprint under authorization and tenant isolation. Given a non-member, unauthorized access is rejected.

### AC-02 (FR-02, FR-03)

Given a sprint whose initial scope contains a parent and two subtasks, and one initial record remains unfinished at end, when commitment reliability is reported, then `initial_scope = 3`, completed initial count follows end-boundary status, and the percentage uses 3 as denominator; no story-point/estimate value affects the calculation.

### AC-03 (FR-03, FR-05)

Given initial scope 4 and 3 of those records completed by sprint end, when report is loaded, then commitment reliability is 75 and carryover is 1.

### AC-04 (FR-04)

Given one task created/assigned into the sprint and one task moved out during the interval, when history covers the interval, then additions is 1 and removals is 1. A return move to the sprint is represented as an additional qualifying transition.

### AC-05 (FR-05)

Given an initial task reopened after a temporary completion before end boundary, when end-boundary history is evaluated, then that task remains unfinished and contributes to carryover. Initial task scope that was already completed at end is excluded.

### AC-06 (FR-06, FR-07)

Given a sprint without `end_date`, when report loads, then metrics requiring the end boundary are unavailable; existing completion behavior still uses current UTC date as defined by existing approval.

### AC-07 (FR-07)

Given history starts after sprint start, or a required snapshot is missing, when report loads, then all metrics dependent on that boundary are `null`; UI distinguishes history unavailable/partial from numeric zero and identifies delayed metadata.

### AC-08 (FR-08)

Given API success, loading, empty, error, or delayed projection, when UI renders, then chart/table states remain equivalent and no API failure or unavailable metric appears as successful zero.

### AC-09 (FR-09)

Given Indonesian or English locale, when page and manual are opened, then titles, formulas, status, table labels, and manual coverage use the active locale and remain text-equivalent.

## 8. Dependency-aware backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Obtain approval of this specification and its recorded metric definitions | Human approval | All AC |
| T2 | Add boundary/scope historical projection or event aggregation needed for initial scope and transition counts | T1 | AC-02..AC-07; projection unit tests |
| T3 | Extend authorized Sprint Completion service and API fields without changing existing completion behavior | T2 | AC-01, AC-02, AC-07; service/API tests |
| T4 | Extend existing Sprint Completion chart/table with three metrics, statuses, and i18n | T3 | AC-03..AC-09; component tests |
| T5 | Update bilingual Insights manual and UI manual catalog copy | T4 | AC-09; manual review |
| T6 | Run focused backend/frontend quality gate and review resulting diff | T3-T5 | All AC |

## 9. Validation and rollout

Minimum validation:
- Existing Sprint Completion tests remain passing.
- Service tests cover initial scope, completed initial, additions/removals, carryover, missing/partial history, future/missing end date, and delayed projection.
- Authorization tests cover private endpoint and workspace isolation.
- Frontend tests cover available zero, unavailable `null`, empty initial scope, no-end-date state, loading/error/empty, and id/en localization.
- Manual pair is structurally and semantically equivalent.
- No menu, route, or module hierarchy change.
- No implementation starts before explicit approval of this specification.

Fitur is read-only; rollout is bersama API/UI and tanpa migration/backfill; historical limitation is shown explicitly.
