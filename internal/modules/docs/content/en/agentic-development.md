---
title: Agent-assisted development
description: How repository instructions, skills, conventions, and the feature-builder agent help coding agents work consistently in Gatra.
section: Agentic development
order: 1
---

**Agentic development** is a way of working in which developers are assisted by
coding agents that can read the codebase, plan changes, edit code, and run
checks. To align the output with the character of a repository, an agent needs
more than a prompt: it must understand project rules, work procedures, patterns
to follow, and completion criteria.

Gatra already provides that foundation. It has instruction entrypoints for
several agent runtimes, a feature skill as the main procedure, a conventions
document as a technical reference, and a `feature-builder` definition for larger
feature work.

> This guide helps coding agents work on Gatra's source code. The agents,
> skills, and instructions are not part of the application binary and do not
> perform tasks autonomously in production.

## Agent guide map

```mermaid
flowchart TB
    Request["Change request"] --> Entry["Repository instruction entrypoint"]
    Entry --> Skill["Feature skill<br/>work procedure"]
    Skill --> Conventions["Conventions<br/>technical patterns"]
    Conventions --> Examples["Module examples<br/>tasks and auth"]
    Examples --> Builder["feature-builder<br/>for appropriately scoped work"]
    Builder --> Checks["Tests and quality gate"]
    Checks --> Review["Review and human decision"]
```

The entrypoint helps an agent find the right guide. The skill explains the
work sequence, while conventions and example modules provide implementation
details. If task scope is large enough, the `feature-builder` definition
provides a more focused work role. Changes must still be checked by a developer
before they are accepted.

## Available components

| Component | Location | Role |
|---|---|---|
| General repository instructions | `AGENTS.md` | Directs agents to the feature procedure that is the source of truth |
| GitHub Copilot instructions | `.github/copilot-instructions.md` | Connects Copilot to the same feature skill and conventions |
| Feature skill | `.opencode/skills/feature/SKILL.md` | Explains feature-building steps from planning through validation |
| Feature conventions | `.opencode/skills/feature/CONVENTIONS.md` | Summarizes Go, React/TypeScript, i18n, SSR, SQLite, testing, and quality-gate patterns |
| Feature-builder agent | `.opencode/agents/feature-builder.md` | Defines roles and deliverables for building a feature comprehensively |
| Reference modules | `internal/modules/tasks/` and `internal/modules/auth/` | Provide examples of CRUD, frontend, session, and UI integration implementations |

`AGENTS.md` and the Copilot instructions intentionally do not copy the entire
procedure. Both point to the skill and conventions so the main guide does not
grow into several different versions. This approach keeps changes to the
feature process centralized in the source document.

## What does the feature skill cover?

The `feature` skill directs an agent to understand requirements before changing
code, choose the closest module as an example, and then build the feature
according to Gatra's structure. Its scope includes:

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
An agent can inspect how Gatra manages sessions in the `auth` module, how CRUD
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

## Recommended workflow

1. State the goal and change boundaries clearly.
2. Have the agent read the repository instruction entrypoint appropriate for
   the tool being used.
3. For feature work, follow the feature skill and conventions; use the `tasks`
   or `auth` module as a reference as needed.
4. Ask the agent to show the changes and test results explicitly.
5. Review the diff, design decisions, and quality-gate results before accepting
   or merging the change.

Each agent runtime may load instructions differently. `AGENTS.md` and the
Copilot instructions provide repository entrypoints, while the skill and agent
definitions live in `.opencode/`. The presence of guide files does not guarantee
that every tool loads them automatically; runtime configuration still matters.

## Benefits and limitations

| Benefit | Limitation to keep in mind |
|---|---|
| Reduces repeated prompts about Gatra's structure | Agents can still misunderstand requirements or miss context |
| Keeps feature implementations closer to conventions | Conventions are guidance; a document does not enforce rules at compile time |
| Reminds agents to run tests and quality gates | Commands must actually be executed and the results checked |
| Makes it easier for agents to find reference modules | Examples need updating when repository patterns change |
| Enables a shared procedure across coding agents through entrypoints | Tool support and instruction-loading methods differ |

Gatra's agentic setup should therefore be understood as a
**development-assistance workflow that is prepared in advance**, not an
autopilot that replaces developers. Agents can accelerate exploration and
implementation, while developers remain responsible for scope, evaluation of
the result, and the decision to merge changes.
