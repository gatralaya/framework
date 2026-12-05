# AGENTS.md

> **Entry point:** this file points any agent runtime (Codex, Anti-Gravity,
> GitHub Copilot, Cursor, etc.) to this repo's authoritative feature-build
> procedure. It only *points to* documents — it does not duplicate them.

## The rule for building a feature

For **any request to add a feature / module / new page / CRUD / implement /
extend** something in the Gatra Framework, follow the `feature` skill:

1. `.opencode/skills/feature/SKILL.md` — step-by-step procedure (must read first,
   follow in order).
2. `.opencode/skills/feature/CONVENTIONS.md` — per-domain conventions (Go,
   React/TS, i18n id/en, SSR skeleton vs hydrated UI, SQLite, tests, quality gate).

Those two files are the single source of truth. Do not re-derive the procedure
from memory or from `AGENTS.md`.

## How to "load" the skill in this runtime

There is no `skill` tool for repo skills in most runtimes. **Open and follow the
file** at the path above. Reference the closest existing module as your template:
`internal/modules/tasks/` (full backend + standalone frontend CRUD) and
`internal/modules/auth/` (session/cookie + embedding a page into `/app`).

## Non-negotiables (from the skill — do not skip)

1. **Colocation** — every file of the feature lives under `internal/modules/<name>/`.
2. **Auto-registration** — `func init() { framework.RegisterModule(Register) }` + blank
   import in `cmd/gatra/main.go` (import order sets route priority).
3. **No hardcoded user-facing text** — all wording via `locales/id.json` and
   `locales/en.json`.
4. **SSR skeleton must match the hydrated UI** — keep geometry identical to avoid
   layout shift.
5. **Tests written AND passing** (exit 0) before reporting done.
6. **Quality gate** — `make lint` and `make test`.

## Quick reference

| Concern | Path |
|---|---|
| Feature procedure (read first) | `.opencode/skills/feature/SKILL.md` |
| Conventions | `.opencode/skills/feature/CONVENTIONS.md` |
| Feature-builder agent plan (OpenCode) | `.opencode/agents/feature-builder.md` |
| Mermaid diagram authoring | `.opencode/skills/mermaid-diagrams/SKILL.md` |
| GitHub Copilot entry point | `.github/copilot-instructions.md` |
| Template module (full CRUD) | `internal/modules/tasks/` |
| Template module (auth/session) | `internal/modules/auth/` |
| Quality gate | `make lint`, `make test` |

Do not write new feature procedures in this file. Keep them in the skill so all
runtimes stay consistent.

For Mermaid diagrams in `internal/modules/docs/content/` or changes to their
renderer, follow `.opencode/skills/mermaid-diagrams/SKILL.md`.
