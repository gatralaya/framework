---
title: Gatra Framework Roadmap
description: Development direction for Gatra Framework based on comparisons with other tools and the gatra-project plan.
section: Guides
order: 20
---

## Scope

This page summarizes the development direction for Gatra Framework. The
comparison basis is on the [Comparison](comparison) page; the detailed work
plan is in the `gatra-project` specification in the repository. Each phase is
ordered by user value and fit with the self-hosted modular monolith model.

This roadmap is a plan, not a promise. Priorities may change based on user
needs.

## What already exists

- **Auth:** passwordless login via email OTP, session cookies, platform admin
  seeding.
- **Workspaces:** personal/shared workspaces, members, roles, invitations,
  ownership transfer.
- **Tasks:** Kanban board, list, archive, backlog, custom status groups (max 12),
  assignment, comments/replies, attachments, archive retention, background
  work.
- **Sprints:** sprint management, Gantt/timeline, burndown/burnup, velocity,
  completion.
- **Insights:** sprint metrics, aging WIP, delivery workload.
- **Messages:** inter-user messaging with read receipts.
- **Mailer:** SMTP, log, and noop providers.
- **Jobs + Scheduler:** job queue and interval scheduling.
- **Docs:** bilingual documentation.
- **WhatsApp:** OTP and simple bot POC.

## Phase 1 — Strengthen the Tasks core (short term, 1–2 releases)

- Add issue keys (for example, `GAT-123`) and an atomic counter per workspace.
- Add issue type (`task`, `story`, `bug`, `epic`) and priority.
- Add labels and task-label relations.
- Add structured filters (type, priority, label, sprint, due date) and text
  search.
- Add a Calendar view to the Tasks module.
- Add issue metadata, labels, and filters in the UI.

## Phase 2 — Activity, notifications, and workflow (medium term, 2–4 releases)

- Add an append-only activity log for task and comment changes.
- Add an activity history UI (comment UI already exists).
- Add notifications via outbox/job (assignment, mention, comment/reply, status)
  with user preferences.
- Add workflow transition rules (status with transitions/validators per role and
  issue type).
- Add watchers (follow/unfollow issues, notification recipients).

## Phase 3 — Hierarchy, reporting, and advanced capabilities (long term, 4+ releases)

- Add issue hierarchy and relations (Epic/Story, blocks, is blocked by, relates
  to).
- Add a roadmap and timeline per workspace (epics and target dates).
- Add bulk operations and import/export (workspace-scoped, failed-record
  reporting).
- Add issue templates per workspace.
- Add Git and CI integration (reference commits/branches/PRs to issues).
- Evaluate a dedicated query language (beyond saved filters).

## Phase 4 — Developer experience and enterprise (long term, 4+ releases)

- Add a CLI for module scaffolding and migrations.
- Improve API documentation and SDKs.
- Add SSO (SAML/OIDC) and SCIM for user provisioning.
- Add audit logs and advanced permission controls.
- Add portfolios and goals across workspaces.
- Add a licensing and billing dashboard for commercial customers.
- Add automation rules (limited triggers/actions, idempotent, audit trail).

## What not to chase

- Real-time chat/video meetings and built-in AI: high cost and outside the
  focus. Better provided as optional integrations.
- Per-user pricing: keep the flat/AGPLv3 model as a differentiator.

## Positioning opportunity

Use the Jira Data Center EOL (March 28, 2029) and the end of new sales
(March 30, 2026): offer an easy self-host migration path with predictable
costs.

## Related

- [Comparison](comparison) — index of all comparisons.
- [Licensing and commercial use](licensing-commercial-use) — licensing model
  and pricing.
- [Tasks module](tasks-module) — current task features.
- [Workspaces module](workspaces-module) — data boundary and collaboration.
- [Modules](modules) — module structure, registration, and conventions.
