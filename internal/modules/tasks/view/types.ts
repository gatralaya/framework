export type TaskStatus = string;

export type ArchiveSettings = {
  archive_after_days: number;
};

export const DEFAULT_ARCHIVE_AFTER_DAYS = 7;

export const TASK_STATUSES: TaskStatus[] = ["todo", "in_progress", "done"];

export const TASK_STATUS_ACCENT: Record<TaskStatus, string> = {
  todo: "border-t-slate-400",
  in_progress: "border-t-amber-500",
  done: "border-t-emerald-500",
};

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
  title: string;
  details: string;
  status: TaskStatus;
  position: number;
  completed_at?: string | null;
  archived_at?: string | null;
  created_at: string;
  updated_at: string;
  created_by?: UserRef | null;
  assignee?: UserRef | null;
  assigned_by?: UserRef | null;
  assigned_at?: string | null;
};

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
