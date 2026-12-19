# Insights Guide

Open **Tasks > Insights** to see the task summary and metrics for the selected
workspace.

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

## Created vs. Resolved & Weekly Throughput

This section on `/insights` displays weekly counts of created vs. resolved tasks, net backlog change, and average weekly throughput over the selected window.

## Lead Time, On-Time Delivery & Workload

This section on `/insights` displays three task-record metrics (including subtasks) for the selected UTC date range:

- **Lead Time (Median & P85)**: elapsed time from task creation (`created_at`) to completion (`completed_at`). When no valid samples exist in the period, the value is shown as `—`.
- **On-Time Delivery Rate**: percentage of completed tasks with a `due_date` finished on or before the end of that UTC day. When no eligible tasks exist, the value is shown as `—`, not `0%`.
- **Workload per Assignee**: table of current active tasks, active overdue tasks, and period-completed tasks per assignee, including an **Unassigned** row.

These metrics read `completed_at` directly from task records (not status-history projections), so reopened and re-completed tasks use their latest completion time.

## Aging WIP & Stale Tasks

The **Aging WIP & Stale Tasks** section on the **Insights** (`/insights`) page shows:

- **Active WIP**: number of active, non-archived tasks that are not `done`.
- **Median Age & Max Age**: median and oldest duration since `updated_at` (falling back to `created_at`).
- **Stale Tasks**: count and percentage of active tasks without updates for at least `7` days (default `stale_days=7`), along with up to 10 oldest stale tasks.
