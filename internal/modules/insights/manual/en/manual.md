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
