# Sprint Metrics Consolidation into `sprints` Module — Handoff

**Spec:** [spec.md](file:///home/dev/project/gatraframework/docs/specs/sprint-metrics-consolidation/spec.md)
**Status:** Implemented & verified (Go backend + Sprint UI routes)

## Summary of Changes

1. **Backend Services (`internal/modules/sprints/`):**
   - Moved `sprint_chart_service.go`, `velocity_service.go`, `sprint_completion_service.go`, and `sprint_metrics_handler_test.go` from `internal/modules/insights/` to `internal/modules/sprints/` (`package sprints`).
2. **Routes & Handlers (`internal/modules/sprints/routes.go`, `handler.go` & `internal/modules/insights/routes.go`, `handler.go`):**
   - Registered `/sprints/burndown`, `/sprints/velocity`, `/sprints/completion`, `/api/sprints/{sprint_id}/chart`, `/api/sprints/{sprint_id}/burndown`, `/api/sprints/velocity`, and `/api/sprints/completion` in `sprints`.
   - Removed sprint metric routes, handlers, and service fields from `insights`.
3. **Frontend UI (`internal/modules/sprints/view/`, `internal/modules/insights/view/`):**
   - Moved `SprintChartApp*`, `Velocity*`, and `SprintCompletion*` components to `internal/modules/sprints/view/components/`.
   - Registered `/sprints/burndown`, `/sprints/velocity`, and `/sprints/completion` under `menuKey: "sprints"` in `internal/modules/sprints/view/private-app.tsx`.
   - Cleaned up `internal/modules/insights/view/private-app.tsx` and `App.tsx` to keep only workspace overview/flow/workload/aging-wip metrics.
4. **Manuals (`internal/modules/sprints/manual/{id,en}/manual.md`):**
   - Documented the consolidated Sprint Metrics routes under `sprints`.

## Verification

- `go test ./internal/modules/sprints/... ./internal/modules/insights/...` — passed (`sprints` and `insights` both `ok`).
- `npx --prefix internal/modules/sprints vitest run internal/modules/sprints/view/App.test.tsx` — passed (14/14 tests).
