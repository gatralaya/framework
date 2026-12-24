---
title: Comparison with Wrike
description: A brief comparison of Gatra Framework with Wrike, including pricing and feature scope.
section: Comparison
order: 12
---

## Scope

This page compares Gatra Framework (specifically the Tasks and Workspaces
modules in this repository) with [Wrike](https://www.wrike.com) based on
publicly available information as of December 2026. Wrike is a work management
platform with tasks, projects, dashboards, and resource planning. Gatra
Framework ships a built-in Tasks module (Kanban board, list, archive, status
groups, assignment) that runs on an instance you host yourself.

This comparison is not a claim of complete feature parity; for Wrike details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Wrike |
|---|---|---|
| Product shape | Self-hosted Go modular monolith framework; built-in Tasks module. | Vendor-hosted work management platform. |
| Pricing model | AGPLv3 free; optional commercial license (proposed). No per-user fee. | Free tier; paid plans per user per month. |
| Free user limit | No seat cap from Gatra; limited by your own infrastructure. | Free tier for small teams; paid plans for larger teams. |
| Hosting | Self-hosted on your VM (one Go binary + SQLite). | Vendor cloud; no self-host option. |
| Board features | Kanban, list, archive, backlog, custom status groups (max 12), assignment, comments, attachments. | Tasks, projects, Kanban/Gantt views, custom workflows, comments, attachments. |
| Planning | Status groups per workspace; owner/member permission rules. | Projects, folders, Gantt charts, resource planning, workload. |
| Integrations | No built-in integrations; JSON API. | Integrations with common business tools. |
| Automation | Background work (archive) via job scheduler. | Automation rules and request forms. |
| Data | SQLite per tenant; data stays on your own infrastructure. | Data in vendor cloud; exports available. |
| AI | No built-in AI. | AI features may be available depending on plan. |

## Pricing concerns (Wrike)

Wrike uses a per-user pricing model with a free tier. Costs grow with the
number of users and the features you need. Points to consider:

- **Per-user billing:** paid plans charge per user per month.
- **Feature gating:** advanced features (Gantt, resource planning, analytics,
  SSO, and others) may be limited to higher plans.
- **Free tier limits:** the free plan covers a small number of users and may
  limit features.

### Estimated annual cost (illustration)

| Team size | Wrike (paid, annual, per user) | Gatra (self-hosted) |
|---|---:|---:|
| 5 users | Paid plan per user x 5 x 12 | $0 license (AGPLv3) + infrastructure cost |
| 10 users | Paid plan per user x 10 x 12 | $0 license + infrastructure cost |
| 30 users | Paid plan per user x 30 x 12 | $0 license + infrastructure cost |

Note: Wrike figures depend on the selected plan and annual rates as of
December 2026. Gatra charges no per-user fee; costs are infrastructure (VM,
backups) and, if you choose a commercial license, the annual license fee
(proposed; see the [Licensing and commercial use](licensing-commercial-use)
page).

## When to choose each

- **Choose Gatra Framework** if you want a self-hosted task tracker with no
  per-seat fees, data staying on your own infrastructure, and a team comfortable
  managing a VM. Suits small/medium teams that only need Kanban, lists, archive,
  and assignment without a large ecosystem.
- **Choose Wrike** if you need a broader work management platform (projects,
  Gantt, resource planning, dashboards) and are willing to pay per user for
  vendor support and integrations. Suits teams managing many projects and
  capacity.

## Accuracy note

The Wrike facts on this page are summarized from the Wrike pricing page
accessed in December 2026. Prices, plans, and features may change; always refer
to the [Wrike pricing page](https://www.wrike.com/price/) for the latest
information. See also [Comparison with Jira](comparison-jira) and
[Licensing and commercial use](licensing-commercial-use).
