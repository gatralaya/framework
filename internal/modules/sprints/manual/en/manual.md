# Sprints

Sprints group active tasks in a workspace. Select a workspace from the switcher
above the left navigation.

## Create and manage sprints

Open **Sprints > Manage Sprints** to manage sprints. Create a sprint with a name
and optional start and end dates. The end date
cannot be earlier than the start date. Use **Edit** to update a sprint or
**Delete** to remove it. Deleting a sprint removes its task associations but
does not delete the tasks.

## Move tasks

Backlog is a view of active **To do** tasks that are not in a sprint; it is not
a sprint. Create tasks from the Backlog or sprint header. Move tasks and
subtasks by dragging them or using the sprint selector. A task moved back to
Backlog returns to **To do** and cannot change status until it is added to a
sprint.

Use the avatar menu to assign or unassign a task. Archived tasks are hidden and
keep their sprint association when restored.

## New-account starter sprints

A new account's personal workspace contains five example sprints, including
completed, current, and future sprints. Future sprints and unavailable history
are shown as unavailable; the system does not represent future work as complete
or fabricate a zero. Retrying onboarding does not change names, dates, or
memberships that the user has edited or deleted.

## Sprint Metrics (Burndown/Burnup, Velocity, Sprint Completion)

Sprint metrics are now consolidated under the **Sprint** module:
- **Burndown / Burnup**: `/sprints/burndown` (`GET /api/sprints/{sprint_id}/chart`)
- **Velocity**: `/sprints/velocity` (`GET /api/sprints/velocity`)
- **Sprint Completion**: `/sprints/completion` (`GET /api/sprints/completion`)
