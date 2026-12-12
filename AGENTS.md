# AGENTS.md

> **Entry point:** this file points any agent runtime (Codex, Anti-Gravity,
> GitHub Copilot, Cursor, etc.) to this repo's authoritative feature-building,
> code-review, and deployment procedures. It only *points to* documents — it
> does not duplicate them.

## The rule for building a major feature

For **major feature work**, as determined by the specification skill's triage,
follow the feature workflow and its implementation procedure:

1. `.opencode/skills/feature-workflow/SKILL.md` — coordinate approved
   requirements, Builder/Reviewer handoffs, and the review loop to `PASS` or
   `BLOCKED`.
2. `.opencode/skills/feature/SKILL.md` — authoritative implementation procedure
   (read and follow in order).
3. `.opencode/skills/feature/CONVENTIONS.md` — per-domain conventions (Go,
   React/TS, i18n id/en, SPA manage vs public SSR, SQLite, tests, quality gate).
4. `.opencode/skills/module-manual/SKILL.md` — create or sync the module's
   Indonesian and English manual when adding a module or changing
   user/operator-visible behavior.

The feature and review skills remain the source of truth for implementation and
review criteria; the workflow skill only coordinates them. Do not re-derive
their procedures from memory or from `AGENTS.md`.

Use the specification skill's major/minor triage for feature requests. Minor
changes do not require a spec or the four-agent workflow; follow the relevant
conventions and focused tests directly.

## How to "load" the skill in this runtime

There is no `skill` tool for repo skills in most runtimes. **Open and follow the
file** at the path above. Reference the closest existing module as your template:
`internal/modules/tasks/` (full backend + standalone frontend CRUD) and
`internal/modules/auth/` (session/cookie + embedding a page into `/app`).
For major feature work, read `.opencode/skills/feature-workflow/SKILL.md`
first; it coordinates the feature skill, builder, and reviewer handoffs.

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
| Feature workflow orchestration | `.opencode/skills/feature-workflow/SKILL.md` |
| Feature procedure (read first) | `.opencode/skills/feature/SKILL.md` |
| Conventions | `.opencode/skills/feature/CONVENTIONS.md` |
| Module manuals (id/en) | `.opencode/skills/module-manual/SKILL.md` |
| Feature-builder agent plan (OpenCode) | `.opencode/agents/feature-builder.md` |
| Code-review procedure | `.opencode/skills/review/SKILL.md` |
| Read-only reviewer agent (OpenCode) | `.opencode/agents/reviewer.md` |
| GCE deploy procedure (read before deploy) | `.opencode/skills/deploy-gce/SKILL.md` |
| Mermaid diagram authoring | `.opencode/skills/mermaid-diagrams/SKILL.md` |
| GitHub Copilot entry point | `.github/copilot-instructions.md` |
| Template module (full CRUD) | `internal/modules/tasks/` |
| Template module (auth/session) | `internal/modules/auth/` |
| Quality gate | `make lint`, `make test` |
| E2E (change mayor) | `bun run e2e` / `make e2e`; prosedur di `.opencode/skills/feature/CONVENTIONS.md` |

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

## The rule for reviewing code

For code-review requests, follow `.opencode/skills/review/SKILL.md`. It defines
how to compare a requested change with its approved requirements, verify
actionable findings, run focused checks, and report results without modifying
the code. `.opencode/agents/reviewer.md` provides a reusable read-only reviewer
role when a separate reviewer agent is appropriate. Security reviews must use
the applicable dedicated security-review procedure.

For adding, editing, translating, or removing documentation in
`internal/modules/docs/content/{id,en}/`, follow
`.opencode/skills/docs-bilingual/SKILL.md`; every page must have a matching
same-slug file in both locales. For Mermaid diagrams or renderer changes, also
follow `.opencode/skills/mermaid-diagrams/SKILL.md`.
