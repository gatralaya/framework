# AGENTS.md

> **Entry point:** this file points any agent runtime (Codex, Anti-Gravity,
> GitHub Copilot, Cursor, etc.) to this repo's authoritative feature-build and
> deployment procedures. It only *points to* documents — it does not duplicate
> them.

## The rule for building a feature

For **any request to add a feature / module / new page / CRUD / implement /
extend** something in the Gatra Framework, follow the `feature` skill:

1. `.opencode/skills/feature/SKILL.md` — step-by-step procedure (must read first,
   follow in order).
2. `.opencode/skills/feature/CONVENTIONS.md` — per-domain conventions (Go,
   React/TS, i18n id/en, SPA manage vs public SSR, SQLite, tests, quality gate).
3. `.opencode/skills/module-manual/SKILL.md` — create or sync the module's
   Indonesian and English manual when adding a module or changing
   user/operator-visible behavior.

Those two files are the single source of truth. Do not re-derive the procedure
from memory or from `AGENTS.md`.

## How to "load" the skill in this runtime

There is no `skill` tool for repo skills in most runtimes. **Open and follow the
file** at the path above. Reference the closest existing module as your template:
`internal/modules/tasks/` (full backend + standalone frontend CRUD) and
`internal/modules/auth/` (session/cookie + embedding a page into `/app`).

## Non-negotiables (from the skill — do not skip)

1. **Colocation** — every file of the feature lives under `internal/modules/<name>/`.
2. **Auto-registration** — `func init() { framework.RegisterModule(Register) }` +
   blank import in `internal/framework/builtins/modules.go`. Module code imports
   `internal/framework/core`; `internal/framework` is the app facade.
3. **No hardcoded user-facing text** — all wording via `locales/id.json` and
   `locales/en.json`.
4. **Manage CRUD is a SPA; public detail may use SSR** — SSR markup must match
   hydrated output only on pages that actually use SSR.
5. **Tests written AND passing** (exit 0) before reporting done.
6. **Quality gate** — `make lint` and `make test`.

## Quick reference

| Concern | Path |
|---|---|
| Feature procedure (read first) | `.opencode/skills/feature/SKILL.md` |
| Conventions | `.opencode/skills/feature/CONVENTIONS.md` |
| Module manuals (id/en) | `.opencode/skills/module-manual/SKILL.md` |
| Feature-builder agent plan (OpenCode) | `.opencode/agents/feature-builder.md` |
| GCE deploy procedure (read before deploy) | `.opencode/skills/deploy-gce/SKILL.md` |
| Mermaid diagram authoring | `.opencode/skills/mermaid-diagrams/SKILL.md` |
| GitHub Copilot entry point | `.github/copilot-instructions.md` |
| Template module (full CRUD) | `internal/modules/tasks/` |
| Template module (auth/session) | `internal/modules/auth/` |
| Quality gate | `make lint`, `make test` |

Do not write new feature procedures in this file. Keep them in the skill so all
runtimes stay consistent.

## The rule for deploying to GCE

For requests to deploy this app to GCE, prepare/review a production deploy, or
modify/debug its deployment scripts, follow the `deploy-gce` skill:

1. Read `.opencode/skills/deploy-gce/SKILL.md` before running deployment
   commands or changing deploy behavior.
2. Treat that skill and its referenced scripts/configuration as the source of
   truth; do not re-derive deployment behavior from this file.
3. Confirm the target GCP project and VM with the user before deploying.

## How to "load" the deploy skill

Open and follow `.opencode/skills/deploy-gce/SKILL.md`. It covers the GCE
deployment workflow, prerequisites, safety checks, verification, and
troubleshooting.

Do not write a separate deployment procedure here; keep it in the skill.

For adding, editing, translating, or removing documentation in
`internal/modules/docs/content/{id,en}/`, follow
`.opencode/skills/docs-bilingual/SKILL.md`; every page must have a matching
same-slug file in both locales. For Mermaid diagrams or renderer changes, also
follow `.opencode/skills/mermaid-diagrams/SKILL.md`.
