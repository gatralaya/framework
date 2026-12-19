# Sprint Completion Metrics — Handoff

**Updated:** 2026-12-19
**Branch/commit:** `main` / `96134f0d`
**Spec status:** Approved by the user on 2026-12-19

## Goal and scope

Extend the existing Sprint Completion report with commitment reliability,
scope additions/removals, and carryover. Keep the existing route, endpoint,
completion formula, menu structure, and task-record unit. No story points,
new menu, or backfill. See `spec.md` for FR-01..FR-10 and AC-01..AC-09.

Approved metric decisions:
- Carryover includes all initial-scope tasks unfinished at the end boundary,
  even if moved out of the sprint.
- Missing `start_date` or `end_date` makes dependent new metrics unavailable.
  Existing completion-rate behavior remains unchanged.

## Backlog

| Task | Status | Notes |
|---|---|---|
| T1 — Approve specification and metric definitions | done | User approval received. |
| T2 — Add/extend history projection for boundaries and scope transitions | done — reviewer APPROVED | R1 deletion semantics and R2 future boundaries verified fixed. |
| T3 — Extend authorized report service/API | done | Added `TestSprintCompletionPendingOutboxEventMarksProjectionDelayed` for R1; `go test ./internal/modules/insights/...` passed. |
| T4 — Extend existing report UI and i18n | done | Extended table, types, locales (`en`/`id`), layout width/table responsiveness, and `SprintCompletionApp.test.tsx`. |
| T5 — Update bilingual Insights manual | done | Updated `internal/modules/insights/manual/{en,id}/manual.md`. |
| T6 — Run quality gates and review | done | `go vet`, `go test ./internal/modules/insights/...`, and `vitest` (39 tests) passed. |

## Worktree and validation

T2–T6 are complete. `go vet ./internal/modules/insights/...`, `go test ./internal/modules/insights/...`, and `npx vitest run internal/modules/insights/view/` (5 files, 39 tests) passed.

## Next step

Ready for final commit/merge or user review.
