export type Workspace = {
  id: string;
  name: string;
  type: "personal" | "shared";
  role: "owner" | "member";
};

export type Sprint = {
  id: string;
  workspace_id: string;
  name: string;
  start_date: string | null;
  end_date: string | null;
  created_at: string;
  updated_at: string;
};

export type SprintTask = {
  id: string;
  workspace_id: string;
  sprint_id?: string | null;
  assignee?: { id: string; email: string } | null;
  title: string;
  details: string;
  status: string;
  parent_task_id?: string;
};

export type WorkspaceMember = {
  id: string;
  email: string;
  role: "owner" | "member";
  joined_at: string;
};

export type Overview = {
  sprints: Sprint[];
  tasks: SprintTask[];
  workspace: Workspace;
};
