import { describe, expect, it, vi } from "vitest";
import {
  archiveTask,
  createTaskGroup,
  createTask,
  createWorkspace,
  deleteTask,
  deleteTaskGroup,
  getArchiveSettings,
  listArchivedTasks,
  listTasks,
  listWorkspaceMembers,
  listWorkspaces,
  restoreTask,
  updateArchiveSettings,
  updateTaskGroup,
  updateTask,
} from "./api";

describe("tasks api", () => {
  it("listTasks memanggil GET /api/tasks", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          tasks: [
            {
              id: "1",
              title: "t",
              details: "",
              status: "todo",
              position: 0,
            },
          ],
        }),
    });
    vi.stubGlobal("fetch", fetchMock);
    const data = await listTasks();
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/tasks",
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
    expect(data.tasks).toHaveLength(1);
    vi.unstubAllGlobals();
  });

  it("memuat arsip dan pengaturan retensi per pengguna", async () => {
    const fetchMock = vi.fn((path: string) =>
      Promise.resolve({
        ok: true,
        json: () =>
          Promise.resolve(
            path.endsWith("/archived")
              ? { tasks: [] }
              : { settings: { archive_after_days: 7 } },
          ),
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    const archived = await listArchivedTasks();
    const settings = await getArchiveSettings();

    expect(archived.tasks).toEqual([]);
    expect(settings.settings.archive_after_days).toBe(7);
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/api/tasks/archived",
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/api/tasks/settings",
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
    vi.unstubAllGlobals();
  });

  it("memperbarui retensi serta mengarsipkan dan memulihkan task", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ settings: { archive_after_days: 14 } }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await updateArchiveSettings(14);
    await archiveTask("task/1");
    await restoreTask("task/1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      "/api/tasks/settings",
      "/api/tasks/task%2F1/archive",
      "/api/tasks/task%2F1/restore",
    ]);
    expect(JSON.parse((fetchMock.mock.calls[0]?.[1] as RequestInit).body as string)).toEqual({
      archive_after_days: 14,
    });
    expect((fetchMock.mock.calls[1]?.[1] as RequestInit).method).toBe("POST");
    expect((fetchMock.mock.calls[2]?.[1] as RequestInit).method).toBe("POST");
    vi.unstubAllGlobals();
  });

  it("createTask mengirim body JSON ke /api/tasks", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          task: {
            id: "2",
            title: "baru",
            details: "",
            status: "in_progress",
            position: 0,
          },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);
    await createTask("baru", "in_progress", "**Detail**");
    const call = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(call[0]).toBe("/api/tasks");
    const [, init] = call;
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body as string)).toEqual({
      title: "baru",
      status: "in_progress",
      details: "**Detail**",
    });
    vi.unstubAllGlobals();
  });

  it("updateTask dan deleteTask memakai /api/tasks/{id}", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({}),
    });
    vi.stubGlobal("fetch", fetchMock);
    await updateTask("a/b", { status: "done", details: "Catatan tugas" });
    await deleteTask("a/b");
    expect((fetchMock.mock.calls[0] as [string])[0]).toBe("/api/tasks/a%2Fb");
    expect(JSON.parse((fetchMock.mock.calls[0] as [string, RequestInit])[1].body as string)).toEqual({
      status: "done",
      details: "Catatan tugas",
    });
    expect((fetchMock.mock.calls[1] as [string])[0]).toBe("/api/tasks/a%2Fb");
    vi.unstubAllGlobals();
  });

  it("CRUD grup memakai endpoint /api/tasks/groups", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          group: {
            id: "group-1",
            name: "Review",
            position: 3,
            is_done: false,
            is_default: false,
          },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await createTaskGroup("Review");
    await updateTaskGroup("group-1", { name: "In Review", position: 2 });
    await deleteTaskGroup("group-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      "/api/tasks/groups",
      "/api/tasks/groups/group-1",
      "/api/tasks/groups/group-1",
    ]);
    expect((fetchMock.mock.calls[0] as [string, RequestInit])[1].method).toBe("POST");
    expect(JSON.parse((fetchMock.mock.calls[1] as [string, RequestInit])[1].body as string)).toEqual({
      name: "In Review",
      position: 2,
    });
    expect((fetchMock.mock.calls[2] as [string, RequestInit])[1].method).toBe("DELETE");
    vi.unstubAllGlobals();
  });

  it("melempar error saat respons tidak ok", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: false,
        json: () => Promise.resolve({ error: "wajib login" }),
      }),
    );
    await expect(listTasks()).rejects.toThrow("wajib login");
    vi.unstubAllGlobals();
  });

  it("mengirim workspace_id pada list dan create task serta assignee", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          tasks: [],
          groups: [],
          workspace: { id: "ws-1", name: "Tim", type: "shared", role: "owner" },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await listTasks("ws 1");
    await createTask("Tugas", "todo", "", "ws-1", "user-1");
    await createTask("Tanpa assignee", "todo", "", "ws-1", null);
    await updateTask("task/1", { assignee_id: null, workspace_id: "ws-1" });

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      "/api/tasks?workspace_id=ws%201",
      "/api/tasks",
      "/api/tasks",
      "/api/tasks/task%2F1",
    ]);
    expect(
      JSON.parse((fetchMock.mock.calls[1]?.[1] as RequestInit).body as string),
    ).toEqual({
      title: "Tugas",
      status: "todo",
      details: "",
      workspace_id: "ws-1",
      assignee_id: "user-1",
    });
    expect(
      JSON.parse((fetchMock.mock.calls[2]?.[1] as RequestInit).body as string),
    ).toEqual({
      title: "Tanpa assignee",
      status: "todo",
      details: "",
      workspace_id: "ws-1",
      assignee_id: null,
    });
    expect(
      JSON.parse((fetchMock.mock.calls[3]?.[1] as RequestInit).body as string),
    ).toEqual({ assignee_id: null, workspace_id: "ws-1" });
    vi.unstubAllGlobals();
  });

  it("memakai endpoint workspace dan anggota", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          workspaces: [],
          members: [],
          workspace: { id: "ws-1", name: "Tim", type: "shared", role: "owner" },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await listWorkspaces();
    await createWorkspace("Tim");
    await listWorkspaceMembers("ws-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      "/api/workspaces",
      "/api/workspaces",
      "/api/workspaces/ws-1/members",
    ]);
    expect(
      JSON.parse((fetchMock.mock.calls[1]?.[1] as RequestInit).body as string),
    ).toEqual({ name: "Tim" });
    vi.unstubAllGlobals();
  });
});
