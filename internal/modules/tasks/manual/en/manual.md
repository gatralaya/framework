# Tasks Guide

Manage work in the currently selected workspace. The tasks and members you
see belong to that workspace.

## Choosing a view

- **Board** shows tasks in status columns. Drag a card to change its status or
  order.
- **List** shows tasks grouped by status. Use the arrows on a card to change
  its order.
- **Backlog** is a dedicated view for active **To do** tasks that are not in a
  sprint. Use this view to create and manage tasks that have not been assigned
  to a sprint.
- **Archive** contains archived tasks. Restore a task to make it active again,
  or delete it if it is no longer needed.

## Searching tasks

Use the **Search tasks** box in the toolbar to find a substring in a task title
or details. Search is case-insensitive, and results update as you type. Board
and List search active tasks; Archive searches only archived tasks in the
selected workspace. Select **Clear search** to show all tasks for the current
view again.

The search query is stored in the URL, so it can be shared and restored after a
page reload. Back and Forward restore the query together with the view and
workspace in the corresponding navigation entry.

## Filtering active tasks by sprint

In **Board** and **List**, use the **Sprint** choice in the toolbar to select
**All**, **Backlog**, or one sprint in the selected workspace. **All** shows
every active task as before; **Backlog** shows only active **To do** tasks
without a sprint; a named sprint shows only active tasks assigned to that
sprint.
Switching workspaces updates both the sprint choices and the matching results.
The filter does not change task data or status and is not shown in **Archive**.
Archive continues to behave as before.

## Managing tasks

- Select **+ Create task** in a column or group to create a **To do** task.
  Tasks without a sprint are in Backlog and cannot change status until they
  are added to a sprint.
- The start date and time and due date can be left blank or set when
  creating or editing a task. An empty start time is not displayed. A due date
  does not change the task status; **Done** remains managed separately.
- Select a card title to open its details. **View** mode shows available
  data—the title, schedule, Markdown details, and subtasks—without forms;
  sections with no data are omitted. Use the button beside the title to switch
  between **Edit** and **View**. If nothing has changed, **Save details** is
  disabled and the dialog explains that there are no changes to save.
- Use the status dropdown to move a task that is already in a sprint to
  another status. A Backlog task remains **To do** until it is added to a
  sprint.
- Select the avatar beside the status to assign the task to a workspace member.
  Select **Unassigned** to clear the assignment.
- Use the up and down arrows to order tasks. In Board view, you can also drag
  cards to move them.
- The **×** button deletes a task. A parent task cannot be deleted while it
  still has subtasks, active or archived; delete the subtasks one by one first.
  Subtasks are never deleted automatically.
- Completed tasks can be moved to Archive. Use **Move completed tasks to Archive after**
  to set the automatic move interval in days. Archiving and restoring apply to each
  task on its own; other tasks are not archived or restored along with it.

## Subtasks

- Create a subtask from the **Subtasks** section of a task's details. That
  section and the add action are not available on a task that is itself a
  subtask.
- A subtask is a full task of its own, with a title, Markdown details, status,
  start and due dates, and its own assignee. A new subtask always starts in
  **To do** with no assignee until you choose one during creation or later. It
  does not inherit the parent's status or assignee.
- Subtasks appear as regular cards or rows on the Board and in the List, in
  their own status group and marked with the parent's title. Their status,
  order, assignee, deletion, and archiving are managed like any other task.
  Changing a subtask never changes the parent's status.
- A parent card shows its active subtask count beside the title.
- A parent's details list its active subtasks and show a **done/total** progress
  count from the subtasks in a done status. A task without subtasks shows no
  progress indicator. Archived subtasks remain in the Archive and keep their
  link to the parent.
- Select a subtask title in the list to open its details modal. In **View**
  mode, its status, assignee, and creation time are shown. Who assigned it and
  when are shown when available. You can change its status and assignee
  directly; use the button beside the title to switch between **Edit** and
  **View**. The pencil button opens the modal directly in **Edit** mode.
- Archiving the parent does not archive its subtasks, and archiving a subtask
  does not archive its parent. Archive and restore stay independent for each
  task; automatic archiving by retention does not change these rules.
- Subtasks follow the same workspace access and Tasks role rules. A subtask
  assignee must be a member of the same workspace. A subtask without a sprint
  also remains **To do** until it is added to a sprint.

## Comments

- Open a task or subtask's details to read the discussion and add a comment.
  Root comments and replies are ordered oldest first.
- Select **Reply** to respond to a comment. A reply to another reply remains in
  the same root comment thread.
- Comments are plain text and limited to 2,000 characters. Line breaks are
  preserved; Markdown is not rendered.
- Authors can edit or delete their own comments. Workspace owners can also
  delete comments by other members. A root comment cannot be deleted while it
  has replies; delete the replies first.
- Comments on archived tasks remain readable, but new comments cannot be added
  until the task is restored. Deleting a task or subtask also deletes all of
  its comments.
- If a thread has more than 50 replies, only the first 50 are displayed.

## Managing status groups

- Select the **+ Add group** button to create a status.
- In List view, groups are collapsed by default. Select a chevron to show the
  tasks in a group.
- Drag the dot handle in a group heading, or use the arrow controls, to change
  the group's order.
- Rename or delete custom groups using the group controls.

## Switching workspaces

Use the workspace selector in the left navigation to view tasks in another
workspace. In a shared workspace, the assignee avatar identifies the member
assigned to each task.
