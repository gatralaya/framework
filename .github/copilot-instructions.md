# Repository Custom Instructions

> **Entry point:** this file tells GitHub Copilot where the repo's feature-build
> and deployment procedures live. It only *points to* authoritative documents
> — it does not duplicate their instructions.

## Canonical source of truth

- Building or extending a feature in this repo follows the **`feature` skill**:
  `.opencode/skills/feature/SKILL.md` (step-by-step) + `.opencode/skills/feature/CONVENTIONS.md`
  (per-domain conventions). Those files are authoritative.
- If this file conflicts with the skill, the `.opencode/skills/` version takes
  precedence. Update the source skill, never copy its rules here.
- Feature work also follows the **`feature-workflow` skill** at
  `.opencode/skills/feature-workflow/SKILL.md` to coordinate builder and
  reviewer handoffs until `PASS` or `BLOCKED`.
- Deploying to GCE follows the **`deploy-gce` skill** at
  `.opencode/skills/deploy-gce/SKILL.md`.
- Reviewing code follows the **`review` skill** at
  `.opencode/skills/review/SKILL.md`; the read-only reviewer role is defined at
  `.opencode/agents/reviewer.md`.

## When to apply

Apply the `feature-workflow` and `feature` skills for requests classified as
major by the specification skill.

Examples: "buat fitur X", "add a module", "implement a CRUD page", "create a
new page".

Use the specification skill's major/minor triage when deciding whether a
request needs a spec. Minor changes do not require a spec or the four-agent
workflow; implement them directly with relevant conventions and focused tests.

## How to "load" the skill in this runtime

This runtime has no `skill` tool for repo skills. **Open and follow the file**:

1. For major work, read `.opencode/skills/feature-workflow/SKILL.md` and coordinate the
   approved spec/plan, builder, reviewer, and feedback loop.
2. Read `.opencode/skills/feature/SKILL.md` and follow its steps in order.
3. Read `.opencode/skills/feature/CONVENTIONS.md` and follow the relevant
   conventions (Go, React/TS, i18n, SPA manage vs public SSR, SQLite, tests, quality gate).
4. When adding a module or changing user/operator-visible module behavior, also
   follow `.opencode/skills/module-manual/SKILL.md` to create or sync both
   locale manuals.
5. If the task is large enough to delegate, use the agent described in
   `.opencode/agents/feature-builder.md` as your operating plan — its rules are
   verbatim from the skill.

## Quick reference

- Feature to build: `.opencode/skills/feature/SKILL.md`
- Feature workflow: `.opencode/skills/feature-workflow/SKILL.md`
- Conventions: `.opencode/skills/feature/CONVENTIONS.md`
- Module manuals: `.opencode/skills/module-manual/SKILL.md`
- Feature-builder agent plan: `.opencode/agents/feature-builder.md`
- Reference modules to mirror: `internal/modules/tasks/`, `internal/modules/auth/`
- Build/quality gate: `make lint`, `make test`

Do not write new feature procedures in this file. Keep them in the skill so all
runtimes (OpenCode, Copilot, Codex, etc.) stay consistent.

## Deploying to GCE

For requests to deploy to GCE, prepare/review a production deploy, configure
deployment settings, or change/debug deployment scripts:

- Read and follow `.opencode/skills/deploy-gce/SKILL.md` before running deploy
  commands or changing deployment behavior.
- The deploy skill and its referenced scripts/configuration are authoritative;
  do not infer deployment steps from these instructions.
- Confirm the target GCP project and VM with the user before deploying.

Do not duplicate the deployment procedure here; update the deploy skill instead.

## Reviewing code

For code-review requests, follow `.opencode/skills/review/SKILL.md` to compare
the change with the user's requirements, report only actionable findings, and
state exactly which checks were run. Use `.opencode/agents/reviewer.md` as a
read-only reviewer role when a separate reviewer agent is appropriate. This
general review procedure does not replace a dedicated security review.

## Bilingual documentation

When adding, editing, translating, or removing content in
`internal/modules/docs/content/{id,en}/`, follow
`.opencode/skills/docs-bilingual/SKILL.md`. Every page must have a matching
same-slug page in both locales.

## Mermaid diagrams

When adding or changing Mermaid diagrams in `internal/modules/docs/content/{id,en}/`,
follow `.opencode/skills/mermaid-diagrams/SKILL.md` as well. That skill is also
the source of truth for changes to the docs Mermaid renderer and styling.
