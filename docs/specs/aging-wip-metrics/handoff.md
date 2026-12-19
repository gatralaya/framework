# Aging WIP & Stale Tasks — Handoff

**Spec:** [spec.md](file:///home/dev/project/gatraframework/docs/specs/aging-wip-metrics/spec.md)
**Status:** Implemented & verified

## Summary of Changes

1. **Backend Service (`internal/modules/insights/aging_wip_service.go`, `aging_wip_service_test.go`):**
   - Implemented `AgingWIPService` and `buildAgingWIPReport` computing `active_wip_count`, `median_age_seconds`, `max_age_seconds`, `stale_count`, `stale_rate_pct`, `includes_synthetic_starter_activity`, and top 10 `stale_tasks` sorted by age descending.
   - Added unit tests `TestBuildAgingWIPReport_Empty` and `TestBuildAgingWIPReport_StaleAndMedian`.
2. **HTTP API (`internal/modules/insights/routes.go`, `handler.go`):**
   - Registered `GET /api/insights/aging-wip` (`AccessPrivate`) with `workspace_id` and optional `stale_days` (default `7`, capped at `90`).
3. **Frontend UI (`internal/modules/insights/view/api.ts`, `App.tsx`, `App.test.tsx`):**
   - Added `AgingWIPReport` type and `getAgingWIP` client in `api.ts`.
   - Rendered the **Aging WIP & Stale Tasks** card (`data-testid="aging-wip-card"`) in `App.tsx` with `—` fallback when no active WIP exists.
4. **Documentation (`internal/modules/insights/manual/{id,en}/manual.md`):**
   - Added Aging WIP & Stale Tasks documentation in both Indonesian and English manuals.

## Verification

- `go test ./internal/modules/insights/...` — passed (`ok github.com/gatralaya/framework/internal/modules/insights 4.500s`).
- `npx --prefix internal/modules/insights vitest run internal/modules/insights/view/App.test.tsx` — passed (9/9 tests).
