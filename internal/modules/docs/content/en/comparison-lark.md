---
title: Comparison with Lark
description: A brief comparison of Gatra Framework with Lark Suite, including per-user pricing and pricing concerns.
section: Comparison
order: 8
---

## Scope

This page compares Gatra Framework (specifically the Tasks module in this
repository) with [Lark Suite](https://www.larksuite.com) (ByteDance) based on
publicly available information as of December 2026. Lark is a vendor-hosted
all-in-one collaboration suite (chat, docs, Base, email, calendar, meetings,
OKR, approvals). Gatra Framework ships a built-in Tasks module (Kanban board,
list, archive, status groups, assignment) that runs on an instance you host
yourself.

This comparison is not a claim of complete feature parity; for Lark details,
always refer to its official documentation.

## Summary of differences

| Aspect | Gatra Framework (this repository) | Lark Suite |
|---|---|---|
| Product shape | Self-hosted Go modular monolith framework; built-in Tasks module. | Vendor-hosted all-in-one collaboration suite. |
| Pricing model | AGPLv3 free; optional commercial license (proposed). No per-user fee. | Per user per month with tiers (Starter/Basic/Pro/Enterprise). |
| Free user limit | No seat cap from Gatra; limited by your own infrastructure. | Starter free up to 20 users. |
| Hosting | Self-hosted on your VM (one Go binary + SQLite). | Vendor cloud; no self-host option. |
| Board features | Kanban, list, archive, backlog, custom status groups (max 12), assignment, comments, attachments. | Base (tables), tasks, docs, wiki, calendar, meetings, OKR, approvals. |
| Communication | No built-in chat/meetings. | Chat, email, video meetings (up to 500 participants on Pro). |
| Automation | Background work (archive) via job scheduler. | 1,000/1,000/50,000/500,000 automation actions per month by plan. |
| Integrations | No built-in integrations; JSON API. | AnyCross, Lark Developer, third-party integrations. |
| Data | SQLite per tenant; data stays on your infrastructure. | Data in vendor cloud; exports available. |
| AI | No built-in AI. | Base AI (limited trial on Starter, expanded on Basic/Pro). |

## Pricing concerns (Lark)

Lark uses a per-user pricing model with tiers. Costs grow with the number of
users and the features you need. Points to consider:

- **Per-user billing:** every member is charged on paid plans. Fast-growing
  teams see bills rise with membership count.
- **Video meeting gating:** group video meetings (up to 500 participants) are
  only on Pro. Starter and Basic only support 1-on-1 meetings.
- **Base AI gating:** Base AI is only a limited trial on Starter and an
  expanded trial on Basic; full features require Pro or Enterprise.
- **Base row limits:** 2,000 rows per table on Starter/Basic, 20,000 on Pro,
  50,000 on Enterprise.
- **Automation limits:** 1,000 actions per month on Starter/Basic, 50,000 on
  Pro, 500,000 on Enterprise.
- **User caps:** maximum 20 users on Starter, 500 on Basic/Pro; Enterprise has
  no limit.
- **SSO only on Enterprise:** single sign-on (SSO) is only on Enterprise
  (quote).

### Estimated annual cost (illustration)

| Team size | Lark Basic (annual, per user) | Lark Pro (annual, per user) | Gatra (self-hosted) |
|---|---:|---:|---:|
| 5 users | ~$360/year ($6×5×12) | ~$720/year | $0 license (AGPLv3) + infrastructure cost |
| 10 users | ~$720/year | ~$1,440/year | $0 license + infrastructure cost |
| 20 users | ~$1,440/year | ~$2,880/year | $0 license + infrastructure cost |

Note: Lark figures are annual per-user rates as of December 2026. Gatra charges
no per-user fee; costs are infrastructure (VM, backups) and, if you choose a
commercial license, the annual license fee (proposed; see the
[Licensing and commercial use](licensing-commercial-use) page).

## When to choose each

- **Choose Gatra Framework** if you want a self-hosted task tracker with no
  per-user fees, data staying on your own infrastructure, and a team comfortable
  managing a VM. Suits small/medium teams that only need Kanban, lists, archive,
  and assignment without a large ecosystem.
- **Choose Lark** if you need an all-in-one collaboration suite (chat, docs,
  Base, meetings, OKR), vendor support, and are willing to pay per user. Suits
  teams that want one tool for communication and work.

## Accuracy note

The Lark facts on this page are summarized from the Lark pricing page accessed
in December 2026. Prices, plans, and feature limits may change; always refer to
the [Lark pricing page](https://www.larksuite.com/en_us/plans) for the latest
information. See also [Comparison with ClickUp](comparison-clickup),
[Comparison with Asana](comparison-asana),
[Comparison with Jira](comparison-jira), and
[Licensing and commercial use](licensing-commercial-use).
