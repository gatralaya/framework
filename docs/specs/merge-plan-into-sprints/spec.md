# Merge Plan into Sprints

**Status:** Approved by user on 2026-12-20  
**Date:** 2026-12-20

## Context and goal

The `plan` package currently registers a separate module and `/plan` page, while
its Gantt UI reads and updates sprint and task data through the existing Sprints
and Tasks APIs. The goal is to make Sprints the sole owning module and keep the
Plan experience available as a Sprints feature.

## Requirements

- **FR-01:** Sprints must register and serve the Plan page and its SPA
  contribution; the `plan` module must no longer register independently.
- **FR-02:** Plan UI, API client, components, and helpers must live under
  `internal/modules/sprints` in newly named `plan_*.{go,ts,tsx}` files where
  appropriate. Functions or exported identifiers that collide with existing
  Sprints identifiers must receive a `Plan` prefix; behavior and existing
  Sprints APIs must remain intact.
- **FR-03:** The Plan manual must be included in the Sprints module and remain
  available in English and Indonesian through the module manual UI.
- **FR-04:** Plan links and menu navigation must resolve within Sprints.

## Decision requiring owner approval

The current page is `/plan`; the Sprints module uses `/sprints`. Recommended:
make `/sprints/plan` the canonical route and preserve `/plan` as a redirect for
existing bookmarks. Confirm this route behavior before implementation.

## Acceptance criteria

- **AC-01:** Only Sprints registers the merged Plan route and contribution.
- **AC-02:** The Plan page works at the approved route and its schedule actions
  still use existing Sprints/Tasks API contracts.
- **AC-03:** Both locale manuals remain available from the Plan page.
- **AC-04:** No duplicate Go or frontend identifiers remain after the move, and
  the old `plan` module is removed.
- **AC-05:** Relevant Go, Vitest, TypeScript, build, and repository quality
  checks pass; because this changes module routing and registration, the
  applicable E2E flow is also verified.
