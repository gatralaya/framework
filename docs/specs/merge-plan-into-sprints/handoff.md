# Handoff: Merge Plan into Sprints

- Updated: 2026-12-20 04:34 UTC
- Branch/commit: `main` / `20ea01df`
- Spec: `docs/specs/merge-plan-into-sprints/spec.md`, approved by user in chat.
- Goal: move Plan ownership and artifacts into Sprints, canonical route
  `/sprints/plan`, retain `/plan` as a redirect.
- Scope: FR-01..FR-04; acceptance AC-01..AC-05.
- Worktree baseline: existing `internal/private` submodule is dirty; do not
  modify or reset it. Spec and handoff are new untracked files.
- Task 1: Implemented. Plan server, UI, tests, and bilingual manual now live in
  Sprints in `plan_*` files; colliding Go functions are Plan-prefixed. Sprints
  owns module registration, menu, route, and SPA contribution. `/sprints/plan`
  is canonical and `/plan` redirects while preserving query parameters. Removed
  old Plan package and imports.
- Review: APPROVED. Reviewer verified AC-01..AC-04 against the current route,
  registry, bilingual manuals, and removed module.
- Validation passed: focused Go tests; focused Vitest (8 files, 63 tests);
  `bun run tsc --noEmit`; `bun run build`; `bun run e2e`; `make lint`; `make
  test` (race Go suite, 57 Vitest files / 422 tests, production env and version
  bump checks). The full test target's release commit/tag output came from its
  isolated version-bump test; main worktree HEAD remained unchanged.
- Worktree includes approved spec/handoff, merge changes, and pre-existing dirty
  `internal/private` submodule. No user changes have been discarded.
- Final diff check: `git diff --check` passed. HEAD remains `20ea01df`; merge
  changes are uncommitted. No further task remains.
