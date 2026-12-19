---
title: Tasks module
description: Kanban board, list, archive, status groups, assignment, and per-workspace archive retention.
section: Features
order: 1
---

## Overview

`tasks` is a built-in module in `internal/modules/tasks/` that provides task
management. It has a private page at `/{username}/tasks`, a **Tasks** menu in `/app` with
Kanban, List, and Archive submenus, and a JSON API under
`/{username}/api/tasks`.

Every task belongs to one workspace. The tasks module depends on the
[Workspaces module](workspaces-module) for the data boundary, roles, and the list
of assignable members.

## Views

The `/tasks` page is a SPA that selects its view through the `view` query string:

- **Kanban** (`view=board`, the default): each status group is a column. Tasks can
  be created in a specific column, moved between groups, and reordered.
- **List** (`view=list`): tasks grouped by status group with the same actions as
  the board.
- **Archive** (`view=archive`): completed tasks that have been archived. Tasks
  can be restored or permanently deleted here.
- **Backlog** (`view=backlog`): active tasks that are not in a sprint. A task
  moved back to the backlog returns to **To do** and cannot change status until
  it is added to a sprint.

The view tabs support left/right arrow navigation plus `role="tab"` and
`aria-selected` attributes. In the archive view, the retention control is
rendered in the same row as the tabs, at the far right.

## Active workspace

- The page reads the active workspace from `?workspace=<id>`.
- When the parameter is absent, the page uses the last selected workspace (stored
  in `localStorage`) or the personal workspace.
- When the requested workspace is not accessible, the page shows a warning and
  falls back to the personal workspace.
- Workspace pills in the application header list every accessible workspace and
  switch the active workspace directly from the header.
- Creating and managing workspaces stays on `/workspaces`, not on the tasks page.

## Task data

| Field | Description |
| --- | --- |
| `title` | Required; trimmed before saving. |
| `details` | Optional. |
| `status` | Status group ID within the workspace. |
| `position` | Order of the task within its group. |
| `assignee` | At most one workspace member; nullable. |
| `assigned_by` | Member who last set the assignee; taken from the session. |
| `assigned_at` | Time of the latest assignment. |
| `created_by` | Task creator; unchanged when assignment changes. |
| `completed_at` | Set when the task enters the `done` group and cleared when it leaves. |
| `archived_at` | Set when the task is archived; `NULL` for active tasks. |

The legacy `owner_id` is retained for migration compatibility, but authorization
always uses workspace membership.

## Status groups

- Every workspace has the default groups `todo`, `in_progress`, and `done`.
- The `done` group marks a task as finished and is required for manual archiving.
- Custom groups can be created, renamed, reordered, and deleted.
- Group names are required, limited to 40 characters, and must be unique
  case-insensitively.
- A workspace can have at most 12 groups.
- Default groups cannot be deleted, and a group can only be deleted when empty.
- Only the workspace owner can manage groups.

## Assignment

- The assignee must be an active member of the same workspace.
- Clearing `assignee_id` also clears `assigned_by_id` and `assigned_at`.
- Setting a new assignee always records the actor from the session, not the
  request body.
- A member removed from the workspace is automatically unassigned.

## Archive

- Manual archiving only applies to tasks in the `done` group.
- Archive retention is stored per workspace in `task_settings.archive_after_days`,
  defaulting to 7 days and never less than 1 day.
- Only the workspace owner can change retention.
- `done` tasks that exceed retention are archived automatically by background
  work.
- Restoring a task clears `archived_at`. Deleting a task from the archive removes
  it permanently.

## Permissions

- **Owner** can manage groups, change archive retention, and delete anyone's
  tasks.
- **Member** can read every task in the workspace, create tasks, update
  title/details/status/position/assignment, archive or restore tasks, and delete
  tasks they created themselves.
- A user without workspace membership cannot view or change its tasks.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/{username}/api/tasks` | List tasks in the active workspace. |
| `POST` | `/{username}/api/tasks` | Create a task. |
| `PATCH` | `/{username}/api/tasks/{id}` | Update a task. |
| `DELETE` | `/{username}/api/tasks/{id}` | Delete a task. |
| `POST` | `/{username}/api/tasks/{id}/archive` | Archive a `done` task. |
| `POST` | `/{username}/api/tasks/{id}/restore` | Restore an archived task. |
| `GET` | `/{username}/api/tasks/archived` | List archived tasks. |
| `GET` | `/{username}/api/tasks/settings` | Read workspace archive retention. |
| `PATCH` | `/{username}/api/tasks/settings` | Change archive retention (owner). |
| `GET` | `/{username}/api/tasks/groups` | List status groups. |
| `POST` | `/{username}/api/tasks/groups` | Create a status group (owner). |
| `PATCH` | `/{username}/api/tasks/groups/{id}` | Rename or reorder a group (owner). |
| `DELETE` | `/{username}/api/tasks/groups/{id}` | Delete an empty group (owner). |
| `GET/POST/PATCH/DELETE` | `/{username}/api/tasks/{task_id}/comments` | Read or manage comments and reply threads. |
| `POST/GET` | `/{username}/api/tasks/attachments/{workspace_id}/{attachment_id}/{filename}` | Upload or download a workspace attachment. |

The `/tasks` page route uses `AccessPublic` so visitors without a session can be
redirected to `/login`; every API endpoint requires a session.

## Data

| Collection | Main fields | Purpose |
| --- | --- | --- |
| `task_items` | `workspace_id`, `owner_id`, `created_by_id`, `title`, `details`, `status`, `position`, `assignee_id`, `assigned_by_id`, `assigned_at`, `started_at`, `due_date`, `completed_at`, `archived_at`, `is_archived`, `created_at`, `updated_at` | Tasks per workspace. |
| `task_groups_v2` | `workspace_id`, `owner_id`, `name`, `position`, `is_done`, `is_default`, `created_at`, `updated_at` | Status groups owned by the workspace. |
| `task_settings_v2` | `workspace_id`, `archive_after_days`, `updated_at` | Archive retention per workspace. |

On the normal request path, the handler determines the workspace owner and
opens that owner's tenant database to store and read the Tasks collections
above. As a result, members of a shared workspace access Tasks data in the
workspace owner's tenant database, not their individual tenant databases.
`tasks.Register` also provides the main database to the handler for account
lookups; the Tasks job queue also uses the main database. The initial service
created with the main database is a fallback when a handler is created without
a `TenantDatabaseResolver`.

## Background work

Archive housekeeping runs through the `tasks.maintenance` job, scheduled every
24 hours as `tasks.daily_maintenance`. The job archives `done` tasks that exceed
workspace retention and cleans up old queued jobs. Its registration pattern is
described in [Module usage example](module-usage).

## Related

- [Workspaces module](workspaces-module) — workspace data boundary and members.
- [Modules](modules) — module structure, registration, and conventions.
