export type Workspace = {
  id: string;
  name: string;
  type: "personal" | "shared";
  role: "owner" | "member";
  created_at: string;
  updated_at: string;
};

export type Sprint = {
  id: string;
  workspace_id: string;
  name: string;
  start_date: string | null;
  end_date: string | null;
};

export type SprintTask = {
  id: string;
  workspace_id: string;
  sprint_id?: string | null;
  title: string;
  status: string;
  started_at: string | null;
  due_date: string | null;
  archived_at?: string | null;
  dependency_task_ids?: string[];
};

export type Overview = {
  sprints: Sprint[];
  tasks: SprintTask[];
  workspace: Workspace;
};
