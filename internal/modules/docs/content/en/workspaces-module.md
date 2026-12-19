---
title: Workspaces module
description: Personal and shared workspaces, members, roles, and collaboration invitations.
section: Features
order: 2
---

## Overview

`workspaces` is a built-in module in `internal/modules/workspaces/` that provides
the collaborative data boundary for other features. The Tasks module uses
workspaces to scope tasks, status groups, archive settings, and assignable
members.

- Standalone page: `/workspaces` (SPA) with the **Workspaces** menu in `/app`.
- JSON API: `/{username}/api/workspaces` and
  `/{username}/api/workspace-invitations`.
- Registration: `framework.RegisterModuleNamed("workspaces", Register)`, followed
  by a blank import in `internal/framework/builtins/modules.go`.

## Dependency direction

Tasks depends on workspaces; workspaces does not import tasks. When a workspace
is deleted, the workspaces module removes rows from `tasks`, `task_groups`, and
`task_settings` through guarded SQL that checks whether each table exists. This
keeps workspaces usable without the tasks module.

## Workspace types

| Type | Creation | Rules |
| --- | --- | --- |
| `personal` | Automatically when an account first needs a workspace | A single owner; cannot be invited to, shared, left, or deleted. |
| `shared` | Created by a user from `/workspaces` | The name is required after trimming and limited to 80 characters; the owner can rename, delete, and invite members. |

Listing workspaces always ensures the personal workspace exists, so clients do
not need to create it themselves. Shared workspaces may reuse names because the
data boundary is still the workspace ID.

## Roles and permissions

- **Owner** can rename and delete a shared workspace, manage invitations, remove
  members, transfer ownership, and change Tasks archive settings.
- **Member** can read tasks and members, create and update tasks, change
  status/position/assignment, archive or restore tasks, and delete tasks they
  created themselves.
- Only the owner can manage membership and invitations. An owner cannot leave or
  be removed until ownership is transferred.

## Members

- `GET /{username}/api/workspaces/{id}/members` returns active members, with the owner
  listed first.
- `POST /{username}/api/workspaces/{id}/members/{user_id}/remove` removes a member
  (owner only).
- `DELETE /{username}/api/workspaces/{id}/members/me` lets a member leave a shared
  workspace.
- A removed member loses access immediately. Task assignments to that member are
  cleared atomically, while the tasks themselves remain.
- Personal workspaces have no membership actions; every membership and
  invitation endpoint rejects them.

## Invitations

- The owner invites by email address; there is no endpoint to search the account
  directory.
- Emails are normalized so matching is case-insensitive.
- Invitation tokens are random, stored as hashes, and returned only once when the
  invitation is created or resent.
- Invitations last 7 days, are single-use, and have the status `pending`,
  `accepted`, `revoked`, or `expired`.
- A pending invitation to the same address is replaced with a new token. Resends
  are subject to a one-minute cooldown so tokens do not rotate continuously.
- The recipient must sign in with the matching email. The invitation preview
  takes the token from the query string, while acceptance sends it in the JSON
  body.
- An invitation grants no access before it is accepted.

## Ownership transfer

`POST /{username}/api/workspaces/{id}/transfer-ownership` moves the owner role to another
member of a shared workspace. The previous owner becomes a member afterwards.
This action is required before an owner can leave the workspace.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/{username}/api/workspaces` | List accessible workspaces. |
| `POST` | `/{username}/api/workspaces` | Create a shared workspace. |
| `GET` | `/{username}/api/workspaces/{id}` | Workspace detail. |
| `PATCH` | `/{username}/api/workspaces/{id}` | Rename a workspace (owner). |
| `DELETE` | `/{username}/api/workspaces/{id}` | Delete a shared workspace and its data (owner). |
| `GET` | `/{username}/api/workspaces/{id}/members` | List workspace members. |
| `POST` | `/{username}/api/workspaces/{id}/members/{user_id}/remove` | Remove a member (owner). |
| `DELETE` | `/{username}/api/workspaces/{id}/members/me` | Leave a shared workspace (member). |
| `GET` | `/{username}/api/workspaces/{id}/invitations` | List pending invitations (owner). |
| `POST` | `/{username}/api/workspaces/{id}/invitations` | Send a new invitation (owner). |
| `POST` | `/{username}/api/workspaces/{id}/invitations/{invitation_id}/resend` | Resend with a new token (owner). |
| `DELETE` | `/{username}/api/workspaces/{id}/invitations/{invitation_id}` | Revoke a pending invitation (owner). |
| `POST` | `/{username}/api/workspaces/{id}/transfer-ownership` | Transfer ownership (owner). |
| `GET` | `/{username}/api/workspace-invitations/{id}?token=...` | Preview an invitation for the recipient. |
| `POST` | `/{username}/api/workspace-invitations/{id}/accept` | Accept an invitation with a token in the body. |

Every API endpoint requires a session. Page routes intentionally use
`AccessPublic` so `/workspaces` can redirect visitors without a session to
`/login`.

## Data

| Table | Main columns | Purpose |
| --- | --- | --- |
| `workspaces` | `id`, `name`, `type`, `created_by_id`, `created_at`, `updated_at` | Collaborative data boundary. |
| `workspace_members` | `workspace_id`, `user_id`, `role`, `joined_at` | Membership and role. |
| `workspace_invitations` | `id`, `workspace_id`, `email`, `invited_by_id`, `token_hash`, `status`, `expires_at`, `created_at` | Pending invitations and their history. |

Task tables are not owned by this module; workspaces only cleans them up when a
workspace is deleted.

## Interface

The `/workspaces` page presents a compact workspace list. Users can create a
shared workspace in a single row, open member management for a shared workspace,
or open Tasks in that workspace. The personal workspace is marked as locked.

The module also provides `WorkspacePills` for the application header. The pills
show every accessible workspace—the personal workspace uses a translated label
and shared workspaces use their names—and switch the active workspace directly
from the header.

## Related

- [Tasks module](tasks-module) — the main consumer of workspaces.
- [Modules](modules) — module structure, registration, and conventions.
