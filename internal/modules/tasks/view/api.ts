import type {
  ArchiveSettings,
  TaskGroup,
  TaskComment,
  TaskCommentThreadsResponse,
  TaskItem,
  TaskStatus,
  TaskAttachment,
  Workspace,
  WorkspaceMember,
} from "./types";
import { t } from "../../../modules/app/view/i18n";
import { attachmentTarget } from "../../../components/markdown-composer/attachments";

async function request(path: string, opts: RequestInit = {}) {
  const res = await fetch(path, {
    ...opts,
    headers: { "Content-Type": "application/json", ...opts.headers },
    credentials: "include",
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || "permintaan gagal");
  return data;
}

function baseURL(username: string) {
  return `/${username}/api/tasks`;
}

function workspacesURL(username: string) {
  return `/${username}/api/workspaces`;
}

type TaskResponse = { task: TaskItem };
type TaskListResponse = {
  tasks: TaskItem[];
  groups?: TaskGroup[];
  workspace?: Workspace;
};
type TaskGroupListResponse = { groups: TaskGroup[] };
type TaskGroupResponse = { group: TaskGroup };
type ArchiveSettingsResponse = { settings: ArchiveSettings };
type WorkspaceListResponse = { workspaces: Workspace[] };
type WorkspaceResponse = { workspace: Workspace };
type WorkspaceMemberListResponse = { members: WorkspaceMember[] };
type TaskCommentResponse = { comment: TaskComment };
type SprintListResponse = {
  sprints: Array<{
    id: string;
    workspace_id: string;
    name: string;
  }>;
};

type TaskAttachmentUploadResponse = {
  attachment?: TaskAttachment;
};

function buffersEqual(left: ArrayBuffer, right: ArrayBuffer) {
  if (left.byteLength !== right.byteLength) return false;
  const leftBytes = new Uint8Array(left);
  const rightBytes = new Uint8Array(right);
  return leftBytes.every((byte, index) => byte === rightBytes[index]);
}

async function validateExistingTaskAttachment(
  path: string,
  file: File,
) {
  try {
    const response = await fetch(path, {
      method: "GET",
      credentials: "include",
    });
    if (!response.ok) throw new Error("attachment not found");
    const [existing, uploaded] = await Promise.all([
      response.arrayBuffer(),
      file.arrayBuffer(),
    ]);
    if (!buffersEqual(existing, uploaded)) {
      throw new Error("attachment does not match");
    }
  } catch {
    throw new Error(t("tasks.attachments.upload_failed"));
  }
}

function scoped(base: string, workspaceID?: string) {
  if (!workspaceID) return base;
  return `${base}?workspace_id=${encodeURIComponent(workspaceID)}`;
}

export async function uploadTaskAttachment(
  ownerNamespace: string,
  workspaceID: string,
  attachmentID: string,
  file: File,
): Promise<TaskAttachmentUploadResponse> {
  const form = new FormData();
  form.append("file", file, file.name);
  const path = attachmentTarget(
    { ownerNamespace, workspaceID },
    attachmentID,
    file.name,
  );
  const response = await fetch(path, {
    method: "POST",
    body: form,
    credentials: "include",
  });
  const data = await response.json().catch(() => ({}));
  if (!response.ok) {
    if (response.status === 409) {
      await validateExistingTaskAttachment(path, file);
      return {};
    }
    throw new Error(data.error || t("tasks.attachments.upload_failed"));
  }
  const uploaded = data?.attachment as TaskAttachment | undefined;
  if (
    !uploaded ||
    uploaded.id !== attachmentID ||
    uploaded.workspace_id !== workspaceID ||
    uploaded.filename !== file.name ||
    uploaded.url !== path ||
    uploaded.size !== file.size
  ) {
    throw new Error(t("tasks.attachments.upload_failed"));
  }
  return { attachment: uploaded };
}

export async function listTasks(
  username: string,
  workspaceID?: string,
): Promise<TaskListResponse> {
  return request(scoped(baseURL(username), workspaceID), {
    method: "GET",
  }) as Promise<TaskListResponse>;
}

export async function listSprints(
  username: string,
  workspaceID?: string,
): Promise<SprintListResponse> {
  return request(
    `/${username}/api/sprints${workspaceID ? `?workspace_id=${encodeURIComponent(workspaceID)}` : ""}`,
    { method: "GET" },
  ) as Promise<SprintListResponse>;
}

export async function listTaskGroups(
  username: string,
  workspaceID?: string,
): Promise<TaskGroupListResponse> {
  return request(scoped(`${baseURL(username)}/groups`, workspaceID), {
    method: "GET",
  }) as Promise<TaskGroupListResponse>;
}

export async function createTaskGroup(
  username: string,
  name: string,
  workspaceID?: string,
): Promise<TaskGroupResponse> {
  return request(`${baseURL(username)}/groups`, {
    method: "POST",
    body: JSON.stringify({ name, workspace_id: workspaceID }),
  }) as Promise<TaskGroupResponse>;
}

export async function updateTaskGroup(
  username: string,
  id: string,
  body: { name?: string; position?: number },
  workspaceID?: string,
): Promise<TaskGroupResponse> {
  return request(
    scoped(`${baseURL(username)}/groups/${encodeURIComponent(id)}`, workspaceID),
    {
      method: "PATCH",
      body: JSON.stringify(body),
    },
  ) as Promise<TaskGroupResponse>;
}

export async function deleteTaskGroup(
  username: string,
  id: string,
  workspaceID?: string,
) {
  return request(
    scoped(`${baseURL(username)}/groups/${encodeURIComponent(id)}`, workspaceID),
    { method: "DELETE" },
  );
}

export async function listArchivedTasks(
  username: string,
  workspaceID?: string,
): Promise<TaskListResponse> {
  return request(scoped(`${baseURL(username)}/archived`, workspaceID), {
    method: "GET",
  }) as Promise<TaskListResponse>;
}

export async function getArchiveSettings(
  username: string,
  workspaceID?: string,
): Promise<ArchiveSettingsResponse> {
  return request(scoped(`${baseURL(username)}/settings`, workspaceID), {
    method: "GET",
  }) as Promise<ArchiveSettingsResponse>;
}

export async function updateArchiveSettings(
  username: string,
  archiveAfterDays: number,
  workspaceID?: string,
): Promise<ArchiveSettingsResponse> {
  return request(`${baseURL(username)}/settings`, {
    method: "PATCH",
    body: JSON.stringify({
      archive_after_days: archiveAfterDays,
      workspace_id: workspaceID,
    }),
  }) as Promise<ArchiveSettingsResponse>;
}

export async function archiveTask(
  username: string,
  id: string,
  workspaceID?: string,
): Promise<TaskResponse> {
  return request(scoped(`${baseURL(username)}/${encodeURIComponent(id)}/archive`, workspaceID), {
    method: "POST",
  }) as Promise<TaskResponse>;
}

export async function restoreTask(
  username: string,
  id: string,
  workspaceID?: string,
): Promise<TaskResponse> {
  return request(scoped(`${baseURL(username)}/${encodeURIComponent(id)}/restore`, workspaceID), {
    method: "POST",
  }) as Promise<TaskResponse>;
}

export async function createTask(
  username: string,
  title: string,
  status: TaskStatus = "todo",
  details = "",
  workspaceID?: string,
  assigneeID?: string | null,
  startedAt?: string | null,
  dueDate?: string | null,
  parentTaskID?: string | null,
): Promise<TaskResponse> {
  return request(baseURL(username), {
    method: "POST",
    body: JSON.stringify({
      title,
      // Status awal subtask ditentukan server; jangan kirim status untuk subtask.
      ...(parentTaskID ? {} : { status }),
      details,
      workspace_id: workspaceID,
      ...(startedAt === undefined ? {} : { started_at: startedAt }),
      ...(dueDate === undefined ? {} : { due_date: dueDate }),
      ...(assigneeID === undefined ? {} : { assignee_id: assigneeID }),
      ...(parentTaskID ? { parent_task_id: parentTaskID } : {}),
    }),
  }) as Promise<TaskResponse>;
}

export async function updateTask(
  username: string,
  id: string,
  body: {
    title?: string;
    details?: string;
    status?: TaskStatus;
    position?: number;
    workspace_id?: string;
    assignee_id?: string | null;
    started_at?: string | null;
    due_date?: string | null;
  },
): Promise<TaskResponse> {
  return request(`${baseURL(username)}/${encodeURIComponent(id)}`, {
    method: "PATCH",
    body: JSON.stringify(body),
  }) as Promise<TaskResponse>;
}

export async function deleteTask(username: string, id: string, workspaceID?: string) {
  return request(scoped(`${baseURL(username)}/${encodeURIComponent(id)}`, workspaceID), {
    method: "DELETE",
  });
}

export async function listWorkspaces(
  username: string,
): Promise<WorkspaceListResponse> {
  return request(workspacesURL(username), { method: "GET" }) as Promise<WorkspaceListResponse>;
}

export async function createWorkspace(
  username: string,
  name: string,
): Promise<WorkspaceResponse> {
  return request(workspacesURL(username), {
    method: "POST",
    body: JSON.stringify({ name }),
  }) as Promise<WorkspaceResponse>;
}

export async function listWorkspaceMembers(
  username: string,
  workspaceID: string,
): Promise<WorkspaceMemberListResponse> {
  return request(
    `${workspacesURL(username)}/${encodeURIComponent(workspaceID)}/members`,
    { method: "GET" },
  ) as Promise<WorkspaceMemberListResponse>;
}

export async function listTaskComments(
  username: string,
  taskID: string,
  workspaceID: string,
  cursor?: string,
): Promise<TaskCommentThreadsResponse> {
  const params = new URLSearchParams({ workspace_id: workspaceID, limit: "20" });
  if (cursor) params.set("cursor", cursor);
  return request(
    `${baseURL(username)}/${encodeURIComponent(taskID)}/comments?${params.toString()}`,
    { method: "GET" },
  ) as Promise<TaskCommentThreadsResponse>;
}

export async function createTaskComment(
  username: string,
  taskID: string,
  body: string,
  workspaceID: string,
  parentCommentID?: string,
  replyToCommentID?: string,
): Promise<TaskCommentResponse> {
  return request(`${baseURL(username)}/${encodeURIComponent(taskID)}/comments`, {
    method: "POST",
    body: JSON.stringify({
      workspace_id: workspaceID,
      body,
      ...(parentCommentID ? { parent_comment_id: parentCommentID } : {}),
      ...(replyToCommentID ? { reply_to_comment_id: replyToCommentID } : {}),
    }),
  }) as Promise<TaskCommentResponse>;
}

export async function updateTaskComment(
  username: string,
  taskID: string,
  commentID: string,
  body: string,
  workspaceID: string,
): Promise<TaskCommentResponse> {
  return request(
    `${baseURL(username)}/${encodeURIComponent(taskID)}/comments/${encodeURIComponent(commentID)}`,
    {
      method: "PATCH",
      body: JSON.stringify({ workspace_id: workspaceID, body }),
    },
  ) as Promise<TaskCommentResponse>;
}

export async function deleteTaskComment(
  username: string,
  taskID: string,
  commentID: string,
  workspaceID: string,
) {
  return request(
    scoped(
      `${baseURL(username)}/${encodeURIComponent(taskID)}/comments/${encodeURIComponent(commentID)}`,
      workspaceID,
    ),
    { method: "DELETE" },
  );
}
