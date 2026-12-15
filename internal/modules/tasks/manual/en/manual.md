# Tasks Guide

Tasks manages work in the selected workspace.

## Choosing a view

- **Board** shows tasks in status columns. Drag cards to change status or order.
- **List** groups tasks by status. Use the arrows to change order.
- **Backlog** shows active **To do** tasks that are not in a sprint. Add a task
  to a sprint before changing its status.
- **Archive** shows archived tasks. Restore a task to make it active again.

## Searching tasks

Use **Search tasks** to find a title or detail. The **Sprint** filter is
available in Board and List.

## Manage tasks

Create a task from a column or group. Select its title to view or edit details;
set dates and an assignee as needed. Use the status menu to change the status
of a task that is in a sprint.

In the details editor when creating a task, editing a task, or editing a
subtask, drag one or more files into the editor, choose files from your device,
or paste an image from the clipboard. Files remain temporary in the browser
and are added as Markdown links; pasted images are added as Markdown images. A
local preview is shown for supported types; other types show their name, type,
and size. Files larger than 10 MB are rejected. Remove an attachment from the
list to remove its preview and every related link.

When **Save** is selected, every pending attachment is uploaded to the active
workspace folder under the workspace owner's namespace. The task or subtask
changes only after every upload succeeds. If an upload fails, the dialog stays
open, changes are not saved, and the attachments can be retried or removed.
Canceling or closing the editor discards temporary attachments. Attachments can
only be accessed by members of the workspace that owns them.
After saving, select an attachment image in a task or subtask detail to open it
in a viewer modal. Other file types remain regular links.

Completed tasks can be moved to Archive. The retention setting controls when
completed tasks are archived automatically. Archiving applies to each task
independently. A parent task cannot be deleted while it has subtasks.

## Subtasks and comments

Create a subtask from its parent task's details. A subtask has its own status,
dates, and assignee; changing or archiving it does not affect the parent.

Open task details to read or add comments. Comments are plain text, up to 2,000
characters. Authors can edit or delete their comments; workspace owners can
also delete members' comments.

## Groups and workspaces

Use the group controls to add, reorder, rename, or delete status groups. Use
the workspace selector in the left navigation to switch workspaces.
