# Insights Guide

Insights summarizes tasks and metrics for the selected workspace.

## Workspace and period

Choose **7**, **14**, or **30 days**, or select **Custom** for a range of up to
two years. Periods use UTC.

## Snapshot

- **Active tasks:** tasks that are not archived.
- **Unassigned:** active tasks without an assignee.
- **Overdue:** unfinished active tasks past their due date.
- The status list shows active task counts by status.

## Metrics

- **Throughput** counts tasks completed for the first time in the selected
  period. Reopened tasks are not counted twice.
- **Median cycle time** measures time from a task's first move out of Todo to
  its first completion in the period. Subtasks count separately.
- The chart shows the number of tasks completed each day.

New accounts include sample task history; a notice appears when the selected
period includes it. Existing accounts are not backfilled with sample data.

If status history is unavailable, the page says so. This differs from zero
throughput, which means history is available but no tasks were completed.
**Projection last updated** shows when metrics were last updated.

## Sprint Burndown and Burnup

Open **Tasks > Insights > Overview** to view the existing workspace summary.
To view a sprint chart, open **Tasks > Insights > Burnup & Burndown**. The page
opens with the **Burndown** tab selected. Use the **Burndown** and **Burnup**
tabs to switch charts, then choose a workspace and sprint to inspect. The sprint
selector includes only sprints from the selected workspace.

- **Burndown** shows unfinished work remaining at the end of each UTC date
  bucket.
- **Burnup** shows completed tasks and sprint total scope at the end of each UTC
  date bucket.
- A genuine numeric zero remains visible as `0`.
- If projection history starts after the beginning of the period, dates before
  the history boundary are marked **Unavailable** and are not treated as zero.
- The daily data table provides a textual value for every date, including
  unavailable values.
- If history is unavailable or a chart request fails, the page shows a clear
  state and does not draw a false zero chart.
- A notice identifies synthetic starter tasks whenever the selected sprint chart
  includes them; it is absent when the displayed period excludes them.

## Velocity

Open **Tasks > Insights > Velocity**, then choose a workspace. The page shows
the trend for every sprint in the selected workspace, in chronological order.
Velocity is the number of completed task records, with each subtask counted as
a separate item; it is not story points.

The reference date is the sprint end date when available. If a sprint has no
end date, the reference date is the current UTC date when the report is loaded,
so its value can change. The bar chart shows the number of tasks completed on
the reference date. The table lists every sprint's name and period, reference
date, velocity, and history status.

- **0** means history is available and no tasks were completed on the reference
  date.
- **Reference date has not arrived** means the sprint end date is in the future;
  velocity is not available yet.
- **History is not available** means the reference date has arrived, but the
  projection has no data for that date. This is not zero.
- **Projection last updated** shows the date the data was updated, when available.
  **Data may be delayed** indicates that projection updates may not be complete.
- A notice identifies synthetic starter tasks when completed sample tasks
  contribute to the displayed velocity.

Data comes from available sprint chart projections. There is no automatic
backfill for history from before projections became available, so older sprints
may remain marked **History is not available**.

## Sprint Completion

Open **Tasks > Insights > Sprint Completion** at
`/insights/sprint-completion`, then choose a workspace with the
**Workspace** selector in the application header. The page shows the completion
percentage for every sprint in the selected workspace in chronological order.
Its purpose is to compare sprint results with the scope at the reference date,
not to measure fulfillment of an initial commitment.

Completion is calculated as:

`completion_rate = completed / total_scope * 100`

`completed` and `total_scope` use task-record counts, including subtasks as
separate items. The reference date is the sprint end date when available. If a
sprint has no end date, it is the current UTC report date, so the value can
change. The **total_scope** denominator is scope at the reference date, not the
number of tasks committed at the start of the sprint.

The chart shows one result per sprint, while the table provides the sprint
name, period, reference date, completed task count, total scope, percentage,
and status in text.

- **0%** means history is available, scope is greater than zero, and no tasks
  were completed on the reference date.
- **Sprint scope is empty** means history is available but `total_scope` is
  zero, so the percentage is `null` and is not shown as 0%.
- **Reference date has not arrived** means the sprint end date is in the future.
  Completed count, scope, and percentage are unavailable and must not be read
  as zero.
- **History is not available** means the reference date has arrived but the
  projection does not cover that date. This is not zero.
- **Data may be delayed** means projection updates may not be complete.
  **Projection last updated** and the history start are shown when that
  metadata is available.

History before the projection became available is not backfilled. If the
workspace has no sprints, the page shows an empty state; an API load failure
shows an error instead of a successful zero percentage. All statuses and values
are available in the text table and are not distinguished by color alone.
