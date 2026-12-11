---
title: Agent-assisted development
description: How repository instructions, feature workflow, builder, and reviewer coordinate agent-assisted development in Gatra Framework.
section: Guides
order: 3
---

**Agentic development** is a way of working in which developers are assisted by
coding agents that can read the codebase, plan changes, edit code, and run
checks. To align the output with the character of a repository, an agent needs
more than a prompt: it must understand project rules, work procedures, patterns
to follow, and completion criteria.

Gatra Framework already provides that foundation. It has instruction entrypoints for
several agent runtimes, a feature workflow skill to coordinate work, the feature
skill and conventions for implementation, `feature-builder` to write code, and
a review skill and reviewer role to check the result.

> This guide helps coding agents work on Gatra Framework's source code. The agents,
> skills, and instructions are not part of the application binary and do not
> perform tasks autonomously in production.

## Agent guide map

```mermaid
flowchart TB
    Request["Change request"] --> Entry["Repository instruction entrypoint"]
    Entry --> Workflow["Feature workflow<br/>coordination"]
    Workflow --> Skill["Feature skill<br/>implementation"]
    Skill --> Conventions["Conventions<br/>technical patterns"]
    Conventions --> Examples["Module examples<br/>tasks and auth"]
    Examples --> Builder["feature-builder<br/>implementation"]
    Builder --> Checks["Tests and quality gate"]
    Checks --> Reviewer["Reviewer<br/>checks diff against specification"]
    Reviewer -->|Findings| Coordinator["Coordinator<br/>forwards report"]
    Coordinator -->|Feedback| Builder
    Reviewer -->|Pass| Decision["Human decision"]
```

The developer sets the requirements and specification. The feature workflow
skill tells the coordinating agent how to apply the feature skill and route
handoffs; conventions and example modules provide implementation details.
`feature-builder` implements the change and runs its required checks. A separate reviewer
compares the latest diff against a specification/plan checklist, assigns IDs to
findings, and sends a structured report to the coordinator. The coordinator
forwards it to the builder; the builder fixes valid findings, reruns checks, and
returns a status for each ID. The reviewer verifies fixes and checks for new
regressions until all criteria and required checks pass (`PASS`), or stops as
`BLOCKED` for a human decision. Only the developer may accept an exception.

## Available components

| Component | Location | Role |
|---|---|---|
| General repository instructions | `AGENTS.md` | Directs agents to the feature and review procedures that are the source of truth |
| GitHub Copilot instructions | `.github/copilot-instructions.md` | Connects Copilot to the feature skill, conventions, and review skill |
| Feature workflow skill | `.opencode/skills/feature-workflow/SKILL.md` | Coordinates Planner, Builder, Reviewer, handoffs, and the loop through `PASS` or `BLOCKED` |
| Feature skill | `.opencode/skills/feature/SKILL.md` | Explains feature-building steps from planning through validation |
| Feature conventions | `.opencode/skills/feature/CONVENTIONS.md` | Summarizes Go, React/TypeScript, i18n, SSR, SQLite, testing, and quality-gate patterns |
| Feature-builder agent | `.opencode/agents/feature-builder.md` | Defines roles and deliverables for building a feature comprehensively |
| Review skill | `.opencode/skills/review/SKILL.md` | Defines the procedure for reviewing diffs against requirements, evidence-based findings, and focused validation |
| Reviewer agent | `.opencode/agents/reviewer.md` | Defines a read-only reviewer role that reports findings without changing code |
| Reference modules | `internal/modules/tasks/` and `internal/modules/auth/` | Provide examples of CRUD, frontend, session, and UI integration implementations |

`AGENTS.md` and the Copilot instructions intentionally do not copy the entire
procedure. Both point to the workflow, feature, conventions, and review skills
so the main guide does not grow into several different versions. This keeps
implementation, coordination, and review procedures centralized in their
source documents.

## What does the feature skill cover?

The `feature` skill directs an agent to understand requirements before changing
code, choose the closest module as an example, and then build the feature
according to Gatra Framework's structure. Its scope includes:

- **Colocation and module registration:** placing feature code in
  `internal/modules/<name>/`, registering the module, and connecting it to the
  application.
- **Go backend:** following required layers such as repository, service,
  handler, and routes without adding unnecessary structure.
- **Frontend and SSR:** placing React/TypeScript inside the module and keeping
  `.gohtml` templates aligned with the UI after hydration.
- **Interface languages:** adding text to the Indonesian and English locales.
- **Validation:** writing and running relevant tests, checking TypeScript types,
  and completing `make lint` and `make test`.

The skill also helps agents recognize design decisions that need to be
confirmed, such as route shape, public or private access, and data schemas.
The goal is not to force all modules to share identical layers, but to make
those decisions follow repository needs and conventions.

## Conventions and examples as working context

Conventions turn general principles into references that can be used directly.
An agent can inspect how Gatra Framework manages sessions in the `auth` module, how CRUD
features are organized in `tasks`, how UI text is translated, and how tests and
quality checks are run.

| Guide | Example decisions supported |
|---|---|
| Go and SQLite | When a repository is needed, where business validation belongs, and how queries follow module patterns |
| React and TypeScript | Where entrypoints and components belong and how shared components are used |
| i18n | UI text keys are added to the Indonesian and English locales |
| SSR and hydration | The server framework preserves the same order and geometry as the hydrated UI |
| Tests and quality gate | Changes are checked with focused tests, type checks, `make lint`, and `make test` |

With real examples, agents do not have to guess patterns from an abstract
description. Developers also have a more consistent starting point when
reviewing the result.

## When should feature-builder be used?

`feature-builder` is a specialized agent definition for building new features
or modules with complete scope. It directs the work to reference the feature
skill and conventions, use the nearest module as a template, and report files,
routes, i18n keys, and tests that have been run.

This agent is most useful when a change spans several parts—for example,
backend, UI, routes, languages, and tests—so all parts must be planned and
verified as one feature. For small changes such as fixing a label or one UI
condition, the guide remains useful as a reference, but running the full
delegation workflow may not be necessary.

After implementation, the review skill provides a procedure for comparing the
diff with the specification, finding verifiable bugs, running focused checks,
and returning findings to the implementer through the coordinator/orchestrator.
`reviewer` is a separate, read-only role from `feature-builder`; it assigns
stable finding IDs and re-checks the latest diff after the builder responds to
each one. The cycle continues until `PASS` or `BLOCKED`; builder tests alone do
not mean the review passed. This general review does not replace a dedicated
security review.

## Recommended workflow

1. State the goal and change boundaries clearly.
2. Have the agent read the repository instruction entrypoint appropriate for
   the tool being used.
3. For feature work, use the feature workflow to coordinate handoffs; follow
   the feature skill and conventions for implementation, and use the `tasks`
   or `auth` module as a reference as needed.
4. Ask the agent to show the changes and test results explicitly.
5. For a separate review, have the reviewer send an ID-based report to the
   coordinator; pass the complete report and same spec/plan to the builder.
6. Have the builder respond to every ID with a fix and tests or evidence for a
   dispute. Ask the reviewer to check the latest diff, close only verified
   findings, and repeat until `PASS` or `BLOCKED`.
7. Accept the result only after reviewing the spec/plan checklist, findings,
   and quality-gate results; exceptions require explicit developer approval.

Each agent runtime may load instructions differently. `AGENTS.md` and the
Copilot instructions provide repository entrypoints, while the skill and agent
definitions live in `.opencode/`. The presence of guide files does not guarantee
that every tool loads them automatically; runtime configuration still matters.

## Benefits and limitations

| Benefit | Limitation to keep in mind |
|---|---|
| Reduces repeated prompts about Gatra Framework's structure | Agents can still misunderstand requirements or miss context |
| Keeps feature implementations closer to conventions | Conventions are guidance; a document does not enforce rules at compile time |
| Reminds agents to run tests and quality gates, and provides a separate review procedure | Commands must actually be executed and the results checked |
| Makes it easier for agents to find reference modules | Examples need updating when repository patterns change |
| Enables a shared procedure across coding agents through entrypoints | Tool support and instruction-loading methods differ |

Gatra Framework's agentic setup should therefore be understood as a
**development-assistance workflow that is prepared in advance**, not an
autopilot that replaces developers. Agents can accelerate exploration and
implementation, while developers remain responsible for scope, evaluation of
the result, and the decision to merge changes.
