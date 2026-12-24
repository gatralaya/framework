---
title: Comparison with Trello
description: A brief comparison of Gatra Framework with Trello, including per-user pricing and pricing concerns.
section: Comparison
order: 6
---

## Scope

This page compares Gatra Framework (specifically the Tasks module in this
repository) with [Trello](https://trello.com) (Atlassian) based on publicly
available information as of December 2026. Trello is a vendor-hosted Kanban
board app popular with small teams. Gatra Framework ships a built-in Tasks
module (Kanban board, list, archive, status groups, assignment) that runs on an
instance you host yourself.

This comparison is not a claim of complete feature parity; for Trello details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Trello |
|---|---|---|
| Product shape | Self-hosted Go modular monolith framework; built-in Tasks module. | Vendor-hosted SaaS (Trello/Atlassian). |
| Pricing model | AGPLv3 free; optional commercial license (proposed). No per-user fee. | Per user per month with tiers (Free/Standard/Premium/Enterprise). |
| Free user limit | No seat cap from Gatra; limited by your own infrastructure. | Free up to 10 collaborators per Workspace. |
| Hosting | Self-hosted on your VM (one Go binary + SQLite). | Vendor cloud; no self-host option. |
| Board features | Kanban, list, archive, backlog, custom status groups (max 12), assignment, comments, attachments. | Kanban boards, cards, checklists, labels, power-ups, calendar/timeline/table views (Premium). |
| Automation | Background work (archive) via job scheduler. | Workspace command runs (250 Free / 1,000 Standard / unlimited Premium). |
| Integrations | No built-in integrations; JSON API. | Power-ups and third-party integrations. |
| Data | SQLite per tenant; data stays on your infrastructure. | Data in vendor cloud; exports available (Premium). |
| AI | No built-in AI. | AI features from Standard up. |

## Pricing concerns (Trello)

Trello uses a per-user pricing model with tiers. Costs grow with the number of
users and the features you need. Points to consider:

- **Per-user billing:** every Workspace member and multi-board guest is charged.
  Fast-growing teams see bills rise with membership count.
- **Multi-board guests are charged:** a guest on a single board is free on paid
  plans, but the same person on two or more boards in the same Workspace counts
  as a multi-board guest and is charged the full member price.
- **Double billing across Workspaces:** if you upgrade multiple Workspaces that
  share members, you pay multiple times for the same people. Consolidate boards
  into one Workspace before upgrading.
- **Feature gating:** Calendar, Timeline, Table, Dashboard, and Map views are
  only on Premium ($10/seat/month, annual). Data export and admin controls are
  also Premium.
- **Free limits:** Free covers only 10 collaborators per Workspace, 10 boards
  per Workspace, 10 MB files, and 250 automation runs per month.
- **Price increase Feb 2027:** starting with renewals on or after
  February 1, 2027, Standard rises from $5 to $6 and Premium from $10 to $12
  per user per month (billed annually). Enterprise is unchanged "at this time".
- **Enterprise minimums:** Enterprise starts at $17.50/seat/month (annual) for
  50–250 users, with a 50-seat minimum and a $10,000 minimum spend; the
  per-seat price drops above 250 users.

### Estimated annual cost (illustration)

| Team size | Trello Standard (annual, per user) | Trello Premium (annual, per user) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 5 users | ~$300/year ($5×5×12) | ~$600/year | $0 license (AGPLv3) + infrastructure cost |
| 10 users | ~$600/year | ~$1,200/year | $0 license + infrastructure cost |
| 25 users | ~$1,500/year | ~$3,000/year | $0 license + infrastructure cost |

Note: Trello figures are annual per-user rates as of December 2026, before the
Feb 2027 increase. Gatra charges no per-user fee; costs are infrastructure
(VM, backups) and, if you choose a commercial license, the annual license fee
(proposed; see the
[Licensing and commercial use](licensing-commercial-use) page).

## When to choose each

- **Choose Gatra Framework** if you want a self-hosted task tracker with no
  per-user fees, data staying on your own infrastructure, and a team comfortable
  managing a VM. Suits small/medium teams that only need Kanban, lists, archive,
  and assignment without a large ecosystem.
- **Choose Trello** if you need a lightweight, low-cost Kanban board with
  power-ups and integrations, vendor support, and are willing to pay per user.
  Suits small teams working with boards and cards.

## Accuracy note

The Trello facts on this page are summarized from the Trello pricing page
accessed in December 2026. Prices, plans, and guest rules may change; always
refer to the [Trello pricing page](https://trello.com/pricing) for the latest
information. See also [Comparison with Asana](comparison-asana),
[Comparison with Jira](comparison-jira), and
[Licensing and commercial use](licensing-commercial-use).
