# Repository Agent Instructions

This file is a routing index, not a second procedure. The referenced skills are
the source of truth; follow the matching agent role when one applies. If an
entry point conflicts with a skill, the skill takes precedence.

## Subagents

These instructions apply to primary agents and delegated subagents working in
this repository. A subagent must follow its assigned role prompt in
`.opencode/agents/` and the applicable skill, stay within the delegated scope,
and report its changes, findings, and validation to its delegator. Role prompts
define responsibilities; skills define the authoritative procedures. For major
feature work, use the handoffs defined by the feature-workflow skill rather
than bypassing the orchestrator.

| Role | Role prompt |
|---|---|
| Planner | `.opencode/agents/planner.md` |
| Orchestrator | `.opencode/agents/orchestrator.md` |
| Builder | `.opencode/agents/feature-builder.md` |
| Reviewer | `.opencode/agents/reviewer.md` |

## Freebuff compatibility

Freebuff does not read `.opencode/` natively. This repository bridges it
without duplicating any procedures or standards:

- `.agents/skills/<name>` are symlinks to `.opencode/skills/<name>`, so
  Freebuff's project skill loader exposes the exact same skills via
  `/skill:<name>` or the `skill` tool.
- `.agents/gatra-*.ts` are thin adapters that read the corresponding
  `.opencode/agents/*.md` role prompt at runtime (`@Deploy GCE`,
  `@Feature Builder`, `@Orchestrator`, `@Planner`, `@Reviewer`). Trust the
  `.agents` directory when Freebuff prompts so these adapters load; for
  non-interactive runs use `--trust-agents` or `CODEBUFF_TRUST_AGENT_DIRS=1`.
  Set `GATRA_FREEBUFF_AGENT_MODEL` to override the adapters' default model.
- Under Freebuff, follow the same role prompts and skills as any other agent:
  skills are the source of truth, and major feature work still uses the
  feature-workflow handoffs rather than bypassing the orchestrator.

## Feature work

- Classify requests as major or minor with
  `.opencode/skills/specification/SKILL.md`.
- For major work, follow `.opencode/skills/feature-workflow/SKILL.md` first.
  It coordinates the approved spec and the planner, orchestrator, builder, and
  reviewer handoffs. Their role prompts are in `.opencode/agents/`.
- Implement using `.opencode/skills/feature/SKILL.md` and
  `.opencode/skills/feature/CONVENTIONS.md`.
- For a new module or user/operator-visible module behavior, also follow
  `.opencode/skills/module-manual/SKILL.md`.
- For minor work, skip the spec workflow and apply the relevant conventions and
  focused validation directly.

## Reviews

Follow `.opencode/skills/review/SKILL.md` and, when a separate reviewer role is
appropriate, `.opencode/agents/reviewer.md`. A dedicated security review uses
its applicable security-review procedure instead.

## Documentation

- For content under `internal/modules/docs/content/{id,en}/`, follow
  `.opencode/skills/docs-bilingual/SKILL.md`.
- For Mermaid content or renderer changes, also follow
  `.opencode/skills/mermaid-diagrams/SKILL.md`.
- For landing-page application screenshots, follow
  `.opencode/skills/landing-captures/SKILL.md`.

## GCE deployment

Before deploying, preparing a production deploy, or changing/debugging deploy
behavior, follow `.opencode/skills/deploy-gce/SKILL.md`. It defines target
validation, confirmation, safety checks, and deployment steps.

Do not copy procedures or implementation rules into this index; update the
authoritative skill instead.
