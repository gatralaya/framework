export type TaskStatus = "todo" | "in_progress" | "done";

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

export type TaskItem = {
  id: string;
  title: string;
  details: string;
  status: TaskStatus;
  position: number;
  completed_at?: string | null;
  archived_at?: string | null;
  created_at: string;
  updated_at: string;
};
