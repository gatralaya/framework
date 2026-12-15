# Insights Guide

Insights shows tasks and metrics for the selected workspace. Data is limited
to that workspace.

## Select a workspace and period

- Use the workspace picker to select a workspace.
- Choose 7, 14, or 30 days. Presets count backward in UTC.
- For another range, choose **Custom**. The maximum range is two years.

## Snapshot

- **Active tasks** are tasks that are not archived.
- **Unassigned** counts active tasks without an assignee.
- **Overdue** counts unfinished active tasks past their due date.
- The status list shows active task counts for each status.

Archived tasks are excluded from the snapshot.

## Metrics

- **Throughput** counts tasks that first move from an unfinished status to a
  done status during the period. Reopening a task does not count it twice.
- **Median cycle time** measures time from the first move out of Todo until the
  first completion during the period. It is the median, not the average.
  Subtasks are counted separately.
- The chart shows the number of first completions per day. Days without
  completions have a value of zero.
- Cards below the chart show throughput and median cycle time.
- New accounts receive sample starter-task history. Metrics include this data
  and show a notice when the selected period includes it. Existing accounts
  are not backfilled.

If status history is unavailable, the page says so; this differs from a period
with zero completed tasks. **Projection last updated** shows the date metrics
were last processed.
