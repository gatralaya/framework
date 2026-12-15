export type TaskStatus = string;

export type ArchiveSettings = {
  archive_after_days: number;
};

export const DEFAULT_ARCHIVE_AFTER_DAYS = 7;

export const TASK_STATUSES: TaskStatus[] = ["todo", "in_progress", "done"];
export const TASK_GROUP_DRAG_TYPE = "application/x-gatra-task-group";

export const TASK_STATUS_DOT: Record<TaskStatus, string> = {
  todo: "bg-slate-400",
  in_progress: "bg-amber-500",
  done: "bg-emerald-500",
};

export type UserRef = {
  id: string;
  email: string;
};

export type TaskItem = {
  id: string;
  workspace_id?: string;
  sprint_id?: string | null;
  title: string;
  details: string;
  status: TaskStatus;
  position: number;
  started_at: string | null;
  due_date?: string | null;
  completed_at?: string | null;
  archived_at?: string | null;
  created_at: string;
  updated_at: string;
  created_by?: UserRef | null;
  assignee?: UserRef | null;
  assigned_by?: UserRef | null;
  assigned_at?: string | null;
  /** ID induk bila task ini adalah subtask; kosong untuk task biasa. */
  parent_task_id?: string;
  /** Metadata tampilan induk, tetap tersedia walau induk diarsipkan. */
  parent?: { id: string; title: string } | null;
};

export function toDateTimeLocalValue(value: string) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "";
  return new Date(date.getTime() - date.getTimezoneOffset() * 60_000)
    .toISOString()
    .slice(0, 19);
}

export function fromDateTimeLocalValue(value: string) {
  return new Date(value).toISOString();
}

export type TaskGroup = {
  id: string;
  workspace_id?: string;
  name: string;
  position: number;
  is_done: boolean;
  is_default: boolean;
  created_at: string;
  updated_at: string;
};

export type WorkspaceType = "personal" | "shared";
export type WorkspaceRole = "owner" | "member";

export type Workspace = {
  id: string;
  name: string;
  type: WorkspaceType;
  role: WorkspaceRole;
  created_at: string;
  updated_at: string;
};

export type WorkspaceMember = {
  id: string;
  email: string;
  role: WorkspaceRole;
  joined_at: string;
};

export type TaskSprint = {
  id: string;
  workspace_id: string;
  name: string;
};

export type TaskComment = {
  id: string;
  workspace_id: string;
  task_id: string;
  parent_comment_id: string | null;
  reply_to_comment_id: string | null;
  body: string;
  commented_at: string;
  edited_at: string | null;
  author?: UserRef | null;
};

export type TaskCommentThread = TaskComment & {
  reply_count: number;
  replies: TaskComment[];
  has_more_replies: boolean;
};

export type TaskAttachment = {
  id: string;
  workspace_id: string;
  filename: string;
  url: string;
  content_type: string;
  size: number;
  created_at: string;
};

export type TaskCommentThreadsResponse = {
  comments: TaskCommentThread[];
  next_cursor: string | null;
};
