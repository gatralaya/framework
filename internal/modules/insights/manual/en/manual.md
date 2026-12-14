# Overview Guide

Workspace Overview shows the active task state in the currently selected
workspace. All snapshot and team metrics are scoped to that workspace and are
available to active members and owners.

## Selecting a workspace and period

- Use the workspace picker at the top of the page to switch projects.
- **7 days**, **14 days**, and **30 days** are counted backward from the
  request time in UTC.
- Choose **Custom**, then enter start and end dates for a custom range. The end
  date cannot precede the start date.

## Reading the snapshot

- **Active tasks** counts every task that is not archived.
- **Unassigned** counts active tasks that have no assignee.
- **Overdue** counts unfinished active tasks whose due time has passed.
- Tasks by status shows the active task count for each workflow status in the
  workspace.

Archived tasks are excluded from the snapshot. These values do not create
individual rankings or performance assessments.

## Reading historical metrics

- **Throughput** counts tasks that first moved from an unfinished status to a
  done status during the period. Reopening and completing a task again does not
  count it twice.
- **Median cycle time** is measured from the first change from Todo to an active
  status, then to the first completion that occurs in the period. Subtasks are
  counted as separate tasks.
- If history is unavailable or no task qualifies, the page shows an unavailable
  or empty state rather than zero as an implication of measured performance.
- **Projection last updated** shows when background processing successfully
  refreshed the metrics. If the projection is behind, the page identifies it as
  stale data.
