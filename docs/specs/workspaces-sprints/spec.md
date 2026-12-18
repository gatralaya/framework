# Sprint Management — Specification

**Status:** Approved
**Owner/approver:** Requestor
**Updated:** 2026-12-12
**Related:** Workspace and task behavior in [`internal/modules/workspaces/model.go`](../../../internal/modules/workspaces/model.go), [`internal/modules/tasks/model.go`](../../../internal/modules/tasks/model.go), and the framework feature conventions in [`.opencode/skills/feature/CONVENTIONS.md`](../../../.opencode/skills/feature/CONVENTIONS.md).

## 1. Problem and context

Workspace members can create and manage tasks, but there is no independent
place to organize those tasks into named sprints. Sprint management therefore
needs to be separated from the Workspaces module. Members also need to filter
active tasks by sprint membership in the existing Tasks Board and List views,
without changing Archive.

The supplied diagram shows multiple sprints and multiple tasks associated with
one sprint. Workspaces define the collaboration boundary
([`workspaces/model.go`](../../../internal/modules/workspaces/model.go)); tasks
also have a `workspace_id`, workflow status, optional parent task, and archive
state ([`tasks/model.go`](../../../internal/modules/tasks/model.go)).

## 2. Goals and success measures

- Workspace members can open a dedicated **Sprints** module from the main
  application menu.
- Members can create, view, edit, and delete sprints for the selected
  workspace inside the Sprints module.
- Members can view active tasks and assign, move, or unassign them; moving an
  active task out of a sprint sets it to Todo. Task status remains visible, and the Sprints
  module provides an explicit assignee control.
- Members can create a Todo task directly in the backlog or a selected sprint,
  and can drag tasks between the backlog and any sprint.
- In the existing Tasks Board and List views, members can filter active tasks
  in the selected workspace to all active tasks, Backlog (active tasks with no
  sprint and Todo status), or one named sprint.
- The existing Tasks Archive view remains unchanged.
- The sprint-to-task relationship is limited to one sprint per task and cannot
  cross workspace boundaries.
- Observable success: a member opens Sprints, creates a sprint, assigns an
  existing active task, reloads the module, and sees the task under that sprint.
- No numeric adoption or performance target has been set.

## 3. Scope and non-goals

### In scope

- A new `sprints` module colocated under `internal/modules/sprints/`.
- A dedicated main-menu item and user-namespace route for the Sprints module.
- A workspace-scoped Sprint list and management UI.
- Sprint name and optional start/end dates.
- A grouped task view containing each sprint and active tasks unassigned to a
  sprint with Todo status in the Sprints module's Backlog.
- Assigning unassigned Todo tasks and moving or unassigning assigned active
  tasks, including subtasks.
- Dragging Todo tasks from Backlog into sprints and active assigned tasks
  between sprints or back to the unassigned state; per-destination task
  composers; read-only task status and an assignee control on task rows in
  Sprints.
- Tabler edit/delete icons for sprint actions as a cosmetic UI choice.
- Filtering active tasks by sprint membership in the existing Tasks Board and
  List views: all active tasks, Backlog (no sprint and Todo), or one sprint
  in the selected workspace.
- Workspace membership enforcement and Indonesian/English UI wording.
- A bilingual module manual for the new module.

### Non-goals

- A Sprints tab in the Workspaces module.
- A separate Sprint management or grouped-work view added to the Tasks module.
  The Tasks view changes in scope are the specified active-task membership
  filter in Board and List and the separate FR-13 UI lock for no-sprint task
  status controls.
- Any change to the Tasks Archive view.
- Sprint badges or other task presentation changes in Tasks Board/List.
- Any Tasks-module change beyond the active Board/List membership filter and
  the separate FR-13 no-sprint/Todo status lock; task creation and assignee
  control described here are in Sprints.
- Sprint status/lifecycle such as planned, active, or completed; dates do not
  change sprint state automatically.
- Velocity, burndown, estimates, capacity, reports, notifications, or
  automation.
- Changing task dates, assignee, comments, archive policy, or parent/subtask
  behavior as a side effect of sprint assignment. Workflow status is also
  unchanged except for the explicit move out of a sprint to unassigned/Backlog,
  which must set Todo. This move is not a general status edit: the resulting
  no-sprint task must remain Todo.
- Assigning archived tasks to sprints. Existing sprint association is retained
  while a task is archived; archived tasks are not shown in the active
  Sprints module and reappear there if restored.

## 4. Actors and workflows

### Actors

- **Workspace member:** any active member of the selected workspace, including
  its owner. The owner is the only member of a personal workspace.

### Main workflow

1. A member opens **Sprints** from the main application menu.
2. The member selects a workspace using the module's workspace context.
3. The member creates a sprint with a name and, optionally, either or both
   dates.
4. The module shows each sprint and its active tasks, plus a separate Backlog
   view of unassigned active Todo tasks. Backlog is not a sprint.
5. The member creates a Todo task from the backlog or a sprint's composer, or
   assigns, moves, or unassigns an existing task by dragging it between the
   Sprints module's Backlog state and any sprint. Backlog is not stored as a
   sprint; it clears the sprint association and changes the task status to Todo.
6. The member can see each task's status and may explicitly change its assignee
   using the avatar control; status is not editable from Sprints. Assignee
   changes are separate from changing sprint association.
7. The member renames or changes sprint dates. Deleting a sprint clears its
   task associations without deleting those tasks; only Todo tasks appear in
   Backlog afterward.

## 5. Requirements

### FR-01 [Must] Manage workspace sprints

An active workspace member must be able to list, create, edit, and delete
sprints in that workspace. One workspace may contain multiple sprints, with
no specified limit. A sprint must have a non-empty name after trimming,
with a maximum length of 80 characters. Start and end dates are independently
optional and use date-only `YYYY-MM-DD` values. If both are provided, the end
date must be the same as or later than the start date. Sprint names do not need
to be unique within a workspace.

### FR-02 [Must] Scope sprint data to its workspace

Each sprint must belong to exactly one workspace. A member must only be able
to read or change sprints in a workspace of which they are an active member.
Personal and shared workspaces use the same sprint behavior; personal
workspaces have only their owner as a member.

### FR-03 [Must] Provide a dedicated Sprints module

Sprint functionality must be registered as a new `sprints` module and exposed
through a dedicated **Sprints** item in the main menu and a dedicated route.
Sprint management and grouped sprint presentation must not require a Workspaces
tab or a Tasks view; Tasks Board/List provide the read-only active-task filter
specified in FR-09 plus the separate FR-13 no-sprint/Todo status lock.

### FR-04 [Must] Associate existing tasks with sprints

An active task, including a subtask, may belong to zero or one sprint. A sprint
may contain many active tasks, with no specified limit. Members must be able
to assign an unassigned Todo task, move an assigned task to another sprint, or
clear its sprint association, including by dragging it between the Sprints
module's Backlog state and any sprint. Backlog is not a sprint or a Sprint
record: it is the derived state of an active task with no sprint association
and Todo status. Every active task with no sprint association must have status
Todo; a task with another status must not be left or created with no sprint
association. The task and sprint
must belong to the same workspace. Moving a task replaces its previous sprint
association; it must not create duplicate associations. When a task is moved
out of a sprint into the unassigned/Backlog state, its status must change to
Todo. Moving between two assigned sprints must not change the task status.

### FR-05 [Must] Preserve task behavior

Changing sprint association must not change a task's position within its
status, dates, assignee, comments, or parent/subtask relationship. Except for
the explicit unassigned/Backlog transition required in FR-04, changing sprint
association must not change workflow status.
Parent tasks and subtasks are assigned independently. A sprint's optional
dates do not constrain task dates or assignment timing. Task status is
displayed read-only in the Sprints module. Its assignee control is a separate
user action and may change only the assignee; it does not implicitly change
sprint association or other task fields.

### FR-06 [Must] Display sprint work in the Sprints module

The Sprints module must show each sprint and its active assigned tasks, plus a
separate Backlog view containing only active unassigned Todo tasks for the
selected workspace. Backlog is not a sprint or a Sprint record. Assigned tasks
in sprints may have any active status, which remains visible and read-only.
Provide a task-creation composer for the Backlog and each sprint. The module
must reflect changes after successful mutations and after reload.

### FR-07 [Must] Handle archived tasks and sprint deletion

Archived tasks must not be assignable, movable, or shown in the Sprints module.
If a task already in a sprint is archived, its association must be preserved;
restoring the task makes it visible under that sprint again.
Deleting a sprint must clear its associations without deleting or otherwise
changing the tasks. Every affected task must become Todo before its association
is cleared, and it then appears in Backlog. This sprint-deletion transition
is the only status change permitted as part of unassignment. Before deleting a sprint
that contains tasks, the UI must ask for confirmation and explain that the
tasks will be preserved.

### FR-08 [Must] Report loading, validation, and mutation outcomes

The Sprints module must show loading, empty, and error states. Invalid names
or date ranges must be rejected with a visible validation message. A failed
create, edit, delete, assignment, move, unassignment, or status mutation must
show an error and must not present the change as successful. API attempts to
set a no-sprint active task to a status other than Todo must be rejected with
a visible or machine-readable validation error; UI status controls must already
be disabled or hidden for those tasks.

### FR-09 [Must] Filter active tasks by sprint in Board and List

The existing Tasks Board and List views must let a member filter active tasks
in the currently selected workspace by sprint membership. Place the Sprint
filter in the page-header row, on the right side of the Tasks page title, as
shown in the supplied reference; do not place it in the toolbar row with the
Board/List/Archive view tabs. The choices must be all active tasks (the
default, preserving the current unfiltered view), Backlog (active tasks with
no sprint and Todo status), or one named sprint belonging to the selected workspace. The
filter itself is read-only: it must only affect which active tasks are shown
and must not change task data or workflow behavior. The separate FR-13
no-sprint/Todo invariant may require disabling or hiding status controls for
no-sprint tasks in Tasks and Sprints, but that invariant is independent of
filter selection and does not make filtering a mutating operation. Sprint
choices and results must follow the selected workspace. The Archive view and
its behavior remain unchanged and do not receive this filter.

### FR-10 [Must] Create tasks in a selected Sprints destination

The Sprints module must provide a task-creation composer for the backlog and
for each sprint. A task created from either composer must belong to the
selected workspace, start with status Todo, and be placed in that composer’s
destination (no sprint for backlog, the selected sprint otherwise).

### FR-11 [Must] Show task status and provide assignee control in Sprints

Backlog and sprint task rows in the Sprints module must display task status as
a non-interactive label and provide an assignee avatar dropdown. The assignee
control defaults to Unassigned when the task has no assignee. Changing the
assignee is an explicit task-field action, separate from sprint assignment or
movement, and must not change the task's sprint association or other fields.
The Sprints page must not provide status-changing dropdowns anywhere, including
task rows, composers, dialogs, sprint headers, and toolbar controls. Sprint
edit/delete actions use Tabler edit/delete icons as a cosmetic presentation
choice. These controls and icons do not expand the Tasks module scope beyond
FR-09. No-sprint tasks elsewhere in Tasks or Sprints must not expose a usable
status-change control; their status remains read-only until sprint assignment.

### FR-12 [Must] Seed the personal workspace after new account creation

When a new account is created successfully, the system must reuse that user's
existing personal workspace if it already exists and must not create a duplicate
personal workspace. Immediately after successful account creation, the personal
workspace must contain or receive the approved complete-seed baseline: five
workspace-scoped sprints and 20 active starter tasks (14 Todo, 4 In Progress,
and 2 Done) plus 3 archived Done tasks, subject to the deterministic timeline
and report-disclosure rules in the Complete New-User Demo Seed specification.
Seeding must be transactional or have equivalent retry-safe recovery: repeating
the same signup-seed operation or retrying a partial seed must not duplicate
the personal workspace, sprint records, tasks, status events, or projection
contributions. Existing personal-workspace tasks and data must be preserved:
seeding must not delete or edit existing tasks, change existing task
relationships or status, or remove existing sprint associations. It may only
create the approved starter records, stable seed metadata, and canonical
projections needed for a new account. Seeded tasks must belong to the personal
workspace and use the selected locale for titles and localized seed content.
The seed operation must validate account success, personal-workspace ownership,
workspace consistency, sprint/task counts and states, and seed provenance before
reporting success. A failure must not present seed success or leave a partial
seed that will be reported as complete; retry must converge without duplicate
records or replacement of user-edited state.

### FR-13 [Must] Enforce the no-sprint/Todo domain invariant

An active task with no sprint association must remain in status Todo. This is
a domain and API invariant for every task mutation and task-creation path, not
only a presentation rule in the Sprints page. The system must reject:

- an attempt to create or update an active task to status other than Todo while
  its sprint association is null or remains null;
- an attempt to move or unassign a task to no sprint without setting it to Todo;
- an attempt to clear a sprint association while retaining a non-Todo status;
- a deletion or restore operation that would leave an active, unassigned task
  in a status other than Todo.

Assignment to a sprint is the state transition that permits the task to change
from Todo to another active workflow status. Once assigned, existing status
controls and API operations may change status subject to the normal workflow
rules. No-sprint status edits are rejected server-side even if an unsupported
UI sends them. UI status controls for no-sprint tasks must be disabled or
hidden across Tasks and Sprints; assignee changes remain available. The
Sprints page must additionally provide no status-changing dropdown anywhere.

### NFR-01 [Must] Authorization and data isolation

The server must validate active workspace membership for every sprint read or
mutation and validate that each task belongs to the same workspace. Hiding
controls in the UI is not an authorization boundary. A user who is not a
workspace member must not be able to access sprint or association data by
changing a URL or request.

### NFR-02 [Must] Localization and accessibility

All user-facing labels, validation messages, and errors must use the existing
Indonesian and English localization patterns. Sprint and assignment controls
and the Tasks Board/List sprint filter must be keyboard operable and expose
accessible names and state.

### NFR-03 [No change] Existing task/workspace behavior

Existing workspace membership, task workflow, archive, and subtask policies
remain in force except for the explicit sprint behavior in FR-01–FR-13.
Tasks Board/List behavior changes by the read-only active-task
sprint-membership filter in FR-09 and by the separate FR-13
no-sprint/Todo status lock: no sprint badges or other sprint
presentation/controls are added there, and filtering itself changes neither
task data nor workflow status. The FR-13 lock requires no-sprint status
controls to be disabled or hidden and remains in effect regardless of which
Sprint filter is selected. Tasks Archive behavior remains unchanged.
No new performance target or operational dependency is introduced.

## 6. Data, interfaces, and constraints

- A sprint record must have a stable ID, workspace ID, name, optional
  start/end dates, and creation/update timestamps.
- The task-to-sprint association must be nullable and enforce at most one
  sprint per task. The implementation may choose a nullable task field or a
  relation table, provided it enforces workspace consistency and behavior.
- Backlog is not a sprint record; it is derived from active tasks with no
  sprint association and Todo status.
- The new module must use the framework module registration and menu
  registration patterns, including `func init() { framework.RegisterModule(Register) }`
  and an explicit import in the built-in modules list.
- The new module must use its own route namespace and UI bundle, following
  framework module colocation conventions.
- Sprint list and mutation responses must expose only records in the authorized
  workspace. Task responses used by the Sprints module must make the sprint
  association available.
- The implementation may add workspace-scoped endpoints under the Sprints
  module namespace or use another existing module boundary, provided the
  observable behavior and authorization contract remain the same.
- Existing task endpoints and Board/List/Archive behavior must remain
  compatible, with the read-only additive active-task filter in Board/List
  described in FR-09 and the separate FR-13 no-sprint/Todo invariant;
  Archive remains unchanged. Do not overload task workflow status or task
  groups to represent sprint membership.
- Task status and sprint association must be validated atomically. The API
  must reject any active-task state in which sprint is null and status is not
  Todo, regardless of which endpoint or UI initiated the mutation.
- All active workspace members may manage sprints and task associations, as
  confirmed by the requestor. Existing restrictions on task deletion and
  workspace administration remain unchanged.
- Signup seeding must identify the personal workspace and account seed
  deterministically enough to make retries idempotent. A seed marker or
  equivalent mechanism must be separate from task/sprint records and must not
  cause existing tasks or workspaces to be deleted or overwritten.

## 7. Decisions, assumptions, risks, and open questions

### Confirmed decisions

The requestor confirmed on 2026-12-12:

- Sprint is a new independent module, not part of Workspaces.
- Sprint appears as a dedicated menu item in the main application navigation.
- Sprint presentation and task assignment are provided in the Sprints module,
  not as a separate view in Tasks; the existing Tasks Board and List views
  provide the active-task sprint-membership filter confirmed below.
- Sprint has a name and independently optional start/end dates.
- One active task can belong to at most one sprint; a sprint can contain many
  tasks.
- All active workspace members can manage sprints and assign tasks.
- Sprint is a simple container with no lifecycle status.
- Deleting a sprint clears its task associations without deleting the tasks;
  only Todo tasks are shown in the Sprints module's Backlog.
- Active subtasks are eligible; archived tasks are not eligible for assignment.
- In Tasks Board and List, active tasks can be filtered to all active tasks,
  backlog, or one named sprint in the selected workspace; Archive is unchanged.
- In the Sprints module, tasks can be dragged between backlog and any sprint;
  each destination has a create-task composer that creates a Todo in that
  destination; task rows show read-only status and an assignee dropdown, with
  Unassigned as the default assignee value; sprint edit/delete use Tabler icons
  cosmetically.
- Moving a task out of a sprint into unassigned/Backlog must set its status to
  Todo; moving between assigned sprints must not change status.
- The Sprints page must have no status-changing dropdown anywhere.
- Any active task with no sprint must remain Todo; status changes are blocked
  by both UI and API until the task is assigned to a sprint. This is a
  domain/API invariant.
- Successful new-account creation reuses the user's existing personal
  workspace (never creates a duplicate) and immediately seeds exactly one
  `Sprint 1` plus six active Todo example tasks: three assigned to that sprint
  and three in derived Backlog. Signup seeding is idempotent and
  task-preserving.
- The approved localized signup example titles are:
  - Sprint 1 tasks: **Rencanakan minggu pertama / Plan the first week**,
    **Susun daftar tugas / Organize the task list**, and
    **Coba alur kerja / Try the workflow**.
  - Backlog tasks: **Kumpulkan ide / Collect ideas**,
    **Siapkan prioritas / Set priorities**, and
    **Catat tindak lanjut / Record follow-ups**.

### Assumptions recorded for approval

- The menu route follows the existing user-namespace pattern, such as
  `/{username}/sprints`.
- Sprint names may repeat within a workspace; IDs distinguish sprint records.
- Sprint dates are calendar dates without a time zone. If both exist, end must
  not precede start.
- An archived task retains its sprint association and reappears in that sprint
  when restored.
- The Sprints module's Backlog is not a sprint; it is the view/state of active
  tasks in the workspace with no sprint association and Todo status. The Tasks
  Board/List backlog filter means active tasks with no sprint association and
  Todo status.
- The active-task filter initially defaults to all active tasks so the current
  Board/List contents are preserved until a member selects a filter.

### Risks and mitigations

- **Sprint and Task data could be mixed across workspace boundaries.** Validate
  workspace membership and task/sprint workspace equality server-side on every
  mutation.
- **Deleting a sprint could be mistaken for deleting its work.** Confirm the
  delete action in the UI and state that task associations will be cleared and
  tasks preserved; only Todo tasks appear in the Sprints module's Backlog.
- **Users may confuse sprint grouping with workflow status.** Keep task status
  visible but read-only in Sprints. Under the separate FR-13 domain/API
  invariant, no-sprint tasks in Tasks must also have status controls disabled
  or hidden; this is required by the no-sprint/Todo lock, not by Sprint
  filtering. Assigned tasks retain normal status behavior.
- **A sprint filter could accidentally affect archived work.** Limit it to
  active tasks in Board/List and leave Archive's current behavior untouched.
- **A new module could duplicate existing shell or menu behavior.** Reuse the
  framework registration, shell, component, routing, and localization patterns.
- **Signup retry could duplicate seed records or overwrite existing work.**
  Reuse the personal workspace, use one idempotent seed transaction or
  retry-safe marker, and preserve all pre-existing tasks and relationships.

## 8. Acceptance criteria

### AC-01 (covers FR-01, FR-02, FR-03)

Given an active member of a workspace, when they open the dedicated Sprints
menu item and create a sprint with a non-empty name and no dates, then the
sprint is saved and appears only in that workspace's sprint list.

### AC-02 (covers FR-01)

Given a sprint form, when the name is blank or exceeds 80 characters, or when
both dates are set and the end date precedes the start date, then the sprint
is not saved and a visible validation message identifies the invalid input.
When either date is omitted or both dates are equal, the sprint can be saved.

### AC-03 (covers FR-01)

Given a saved sprint, when an active workspace member changes its name or
dates, then the updated values appear in the Sprints module and after reload.

### AC-04 (covers FR-04, FR-05, FR-06)

Given two sprints in the same workspace and an active task in that workspace,
when a member assigns the task to one sprint, then the task appears under that
sprint in the Sprints module with its existing status and task details unchanged.

### AC-05 (covers FR-04, FR-05)

Given an active task in the backlog or any sprint, when a member drags it to
another sprint or to/from backlog, then it appears in the destination sprint
when assigned there. Returning it to the Sprints module's Backlog clears its
sprint association and changes its status to Todo. A task moved between two
sprints remains in its existing status. The move does not change assignee,
dates, comments, or parent/subtask relationship.

### AC-06 (covers FR-02, FR-04, NFR-01)

Given a user who is not a member of workspace A, when they attempt to read its
sprint data, then the server rejects the request without exposing that data.
Given a user who is a member of both workspace A and workspace B, when they
attempt to associate a task from A with a sprint in B, then the server rejects
the cross-workspace association and changes neither record.

### AC-07 (covers FR-07)

Given an active task assigned to a sprint, when it is archived, then it is
absent from the Sprints module but retains its association; when restored,
it reappears under the same sprint.

### AC-08 (covers FR-07)

Given a sprint containing tasks, when a member confirms deleting the sprint,
then the sprint is removed and its tasks remain intact with no sprint
association and all affected tasks become Todo and appear in Backlog. No task
fields other than sprint association and the required status normalization
are changed.

### AC-09 (covers FR-06, FR-08)

Given a workspace with no sprints, when the Sprints module loads, it identifies
that no sprint exists and offers the next action to create one, while still
showing active unassigned Todo tasks in Backlog. Given a workspace with no
active unassigned Todo tasks, Backlog shows an explicit empty state. Given a
load or mutation failure, a visible error is shown and failed changes are not
presented as saved.

### AC-10 (covers NFR-02)

Given Indonesian or English locale and keyboard-only input, when a member
manages sprints, assigns a task, or filters active tasks in Board/List, then
all visible strings use the selected locale and every control is reachable and
operable by keyboard with an accessible name.

### AC-11 (covers FR-09, NFR-03)

Given a selected workspace containing active tasks in multiple sprints and
active unassigned tasks, when a member opens Board or List, then all active
tasks are shown by default, and the Sprint filter appears on the right side of
the Tasks page title in the page-header row, separate from the view-tabs
toolbar. When they select backlog, only active tasks with no sprint and Todo
status are shown;
when they select a named sprint, only active tasks assigned to that sprint in
the selected workspace are shown. Switching the selected workspace updates
the available sprint choices and matching results. The filter does not change
task data, and the Archive view continues to behave as it did before this
feature.

### AC-12 (covers FR-06, FR-10)

Given the Sprints module for a workspace, when a member creates a task from
the backlog composer or a sprint composer, then the new task has status Todo
and appears in the selected destination after creation and reload.

### AC-13 (covers FR-05, FR-11)

Given a task in backlog or a sprint, its row displays the task status without
offering a status-changing control; no status-changing dropdown appears
anywhere on the Sprints page. When a member changes its assignee from the
avatar dropdown, only the assignee changes and its sprint association remains
unchanged. A task without an assignee displays Unassigned. Sprint edit/delete
actions display Tabler edit/delete icons; these icons are cosmetic and do not
alter action behavior.

### AC-14 (covers FR-12)

Given a successful new-account signup, when account creation completes, then
the system reuses the user's existing personal workspace or uses the personal
workspace just created for that account, does not create a second personal
workspace, and immediately provides exactly one sprint named `Sprint 1` plus
six active Todo example tasks. Three example tasks belong to `Sprint 1` and
three have no sprint association and appear in derived Backlog. All six tasks
belong to the personal workspace and have no assignee unless seed copy
explicitly requires otherwise.

### AC-15 (covers FR-12)

Given an existing personal workspace with tasks and sprint associations,
when the signup seed is retried or account creation resumes after a partial
failure, then no existing task or relationship is edited or deleted, no
workspace/sprint duplicate is created, and the retry converges to exactly one
seeded `Sprint 1` plus exactly six seeded example Todo tasks across the
required three-assigned/three-backlog distribution. If the seed cannot be
validated or completed, the UI/API must not report the seed as successful and
a retry must be able to complete the missing seed safely.

### AC-16 (covers FR-13)

Given an active task with no sprint association, when a member attempts to
change its status in Tasks or Sprints—or an API or integration caller submits
such a status change—then no status change is made and the UI control is
disabled or hidden, or the API returns a validation rejection. The task
remains active and Todo in Backlog. When that task is assigned to a sprint,
normal status controls and API status transitions become available. Removing
the task from the sprint, including by delete-sprint unassignment, atomically
sets status to Todo and clears the sprint association.

## 9. Task backlog

| ID | Deliverable | Depends on | Validation |
|---|---|---|---|
| T1 | Add sprint persistence and workspace-scoped service/API behavior, including module registration, authorization, date/name validation, task association, archive handling, no-sprint/Todo invariant enforcement, safe sprint deletion, and idempotent/task-preserving signup seeding for the personal workspace. | — | AC-01–AC-08, AC-14–AC-16 |
| T2 | Add the dedicated `sprints` module, main-menu entry, route, workspace context, and localized accessible create/edit/delete UI. | T1 | AC-01–AC-03, AC-08–AC-10 |
| T3 | Add grouped sprint and backlog task presentation, drag-to-move interactions, per-destination Todo composers, read-only status labels, and explicit assignee controls without implicit task-field changes on association updates. | T1, T2 | AC-04–AC-09, AC-12–AC-13 |
| T4 | Add focused integration/E2E coverage for module/menu behavior, workspace isolation, association lifecycle, drag movement, task composers and assignee controls, archive/restore, deletion, no-sprint/Todo invariant enforcement, failure states, Board/List filtering, signup seeding/idempotency/task preservation, and bilingual module manuals. | T1, T2, T3, T5 | AC-01–AC-16 |
| T5 | Add the active sprint-membership filter to existing Tasks Board and List views; do not change Archive. | T1, T2 | AC-11 |

## 10. Validation, rollout, and operations

- Unit/service tests must cover sprint name/date validation, workspace
  authorization, task/sprint workspace matching, one-sprint-per-task behavior,
  archived task handling, task-preserving sprint deletion, and signup seed
  reuse/idempotency/task preservation.
- API/integration tests must prove a non-member cannot read or mutate sprint
  data and that cross-workspace task association is rejected. They must also
  prove every task mutation/API endpoint rejects an active no-sprint task whose
  status is not Todo and rejects status changes for no-sprint tasks.
- UI tests must cover module loading/empty/error states, workspace context,
  sprint CRUD, drag assignment/movement/unassignment, per-destination task
  creation with Todo status, read-only task status labels, explicit assignee
  changes, localized labels, and visible mutation errors. Verify task
  association changes do not implicitly change task fields and the assignee
  control does not implicitly change sprint association.
- Tasks UI tests must verify the Board/List choices for all active tasks,
  backlog, and a named sprint; confirm options/results follow the selected
  workspace; and prove the filter leaves task data untouched and Archive
  behavior unchanged.
- Signup integration tests must prove that successful account creation reuses
  the personal workspace, creates one `Sprint 1` and exactly six Todo example
  tasks (three sprint-assigned and three in derived Backlog), rejects or
  reports partial seed failure, and converges safely when the seed is retried
  without changing existing tasks or relationships.
- E2E coverage must verify opening Sprints from the main menu, creating a
  sprint, assigning an existing task, reloading, and safely deleting a
  populated sprint; creating Todo tasks from backlog and sprint composers;
  dragging tasks between backlog and sprints; confirming task status is
  displayed without a status-changing dropdown and using the assignee dropdown;
  moving a task out of a sprint to Backlog and verifying it becomes Todo;
  confirming no-sprint status controls are disabled or hidden while direct API
  status changes are rejected;
  verifying successful signup creates the personal-workspace seed and retrying
  signup seeding leaves existing tasks intact;
  and filtering active tasks in Board and List while confirming Archive is
  unchanged and Tasks Board/List have no sprint badges or other sprint
  controls.
- The implementation must provide a migration that preserves existing tasks;
  existing tasks start with no sprint association, and every active task with
  no sprint association must be normalized to Todo so only Todo tasks appear
  in the Sprints module's Backlog. Task records and other fields must be
  preserved; status normalization is required by the domain invariant.
  Migration behavior must be safe on repeated application.
- Board/List filter tests must cover all active tasks, backlog, and one sprint
  scoped to the selected workspace, and confirm the Archive view remains
  unchanged.
- Rollout requires no special operational procedure beyond the application's
  standard migration and deployment process. Rollback must not delete existing
  tasks; if sprint data cannot be preserved by a reverse migration, document
  that limitation before rollout.

## Readiness checklist

- [x] Problem, actors, current behavior, and expected outcome are clear.
- [x] Important current-state facts cite repository sources.
- [x] Scope, access behavior, data boundaries, and compatibility are specified.
- [x] Requirements, acceptance criteria, backlog, and validation are
      traceable.
- [x] Product decisions confirmed by the requestor are separated from
      implementation constraints.
- [x] No unresolved product question blocks approval.
- [x] Human approval of this revised specification.
