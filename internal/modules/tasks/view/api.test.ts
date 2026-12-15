import { describe, expect, it, vi } from "vitest";
import { t } from "../../../modules/app/view/i18n";
import {
  archiveTask,
  createTaskGroup,
  createTask,
  createTaskComment,
  createWorkspace,
  deleteTask,
  deleteTaskGroup,
  deleteTaskComment,
  getArchiveSettings,
  listArchivedTasks,
  listTasks,
  listTaskComments,
  listWorkspaceMembers,
  listWorkspaces,
  restoreTask,
  updateArchiveSettings,
  updateTaskGroup,
  updateTask,
  updateTaskComment,
  uploadTaskAttachment,
} from "./api";

const USERNAME = "test@example.com";

describe("tasks api", () => {
  it("mengunggah attachment lewat multipart ke namespace owner", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          attachment: {
            id: "attachment-1",
            workspace_id: "workspace-1",
            filename: "report final.txt",
            url: "/owner%40example.com/api/tasks/attachments/workspace-1/attachment-1/report%20final.txt",
            content_type: "text/plain",
            size: 8,
            created_at: "2026-12-15T00:00:00Z",
          },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);
    const file = new File(["report!!"], "report final.txt", { type: "text/plain" });

    const result = await uploadTaskAttachment(
      "owner@example.com",
      "workspace-1",
      "attachment-1",
      file,
    );

    expect(fetchMock).toHaveBeenCalledWith(
      "/owner%40example.com/api/tasks/attachments/workspace-1/attachment-1/report%20final.txt",
      expect.objectContaining({
        method: "POST",
        credentials: "include",
      }),
    );
    const body = (fetchMock.mock.calls[0]?.[1] as RequestInit).body as FormData;
    expect(body.get("file")).toBeInstanceOf(File);
    expect((body.get("file") as File).name).toBe("report final.txt");
    expect(result.attachment?.url).toContain("report%20final.txt");
    vi.unstubAllGlobals();
  });

  it("menerima attachment yang sudah tersimpan setelah respons upload hilang", async () => {
    const file = new File(["data"], "report.txt", { type: "text/plain" });
    const path =
      "/owner%40example.com/api/tasks/attachments/workspace-1/attachment-1/report.txt";
    const fetchMock = vi
      .fn()
      .mockRejectedValueOnce(new TypeError("response lost"))
      .mockResolvedValueOnce({
        ok: false,
        status: 409,
        json: () => Promise.resolve({ error: "attachment already exists" }),
      })
      .mockResolvedValueOnce({
        ok: true,
        arrayBuffer: () => Promise.resolve(new TextEncoder().encode("data").buffer),
      });
    vi.stubGlobal("fetch", fetchMock);

    await expect(
      uploadTaskAttachment(
        "owner@example.com",
        "workspace-1",
        "attachment-1",
        file,
      ),
    ).rejects.toThrow(TypeError);
    await expect(
      uploadTaskAttachment(
        "owner@example.com",
        "workspace-1",
        "attachment-1",
        file,
      ),
    ).resolves.toEqual({});

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1]?.[0]).toBe(path);
    expect(fetchMock.mock.calls[1]?.[1]).toEqual(
      expect.objectContaining({ method: "POST", credentials: "include" }),
    );
    expect(fetchMock.mock.calls[2]?.[0]).toBe(path);
    expect(fetchMock.mock.calls[2]?.[1]).toEqual(
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
    vi.unstubAllGlobals();
  });

  it("tetap menolak 409 bila attachment yang ada tidak sama", async () => {
    const file = new File(["data"], "report.txt", { type: "text/plain" });
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValueOnce({
          ok: false,
          status: 409,
          json: () => Promise.resolve({ error: "attachment already exists" }),
        })
        .mockResolvedValueOnce({
          ok: true,
          arrayBuffer: () =>
            Promise.resolve(new TextEncoder().encode("other").buffer),
        }),
    );

    await expect(
      uploadTaskAttachment(
        "owner@example.com",
        "workspace-1",
        "attachment-1",
        file,
      ),
    ).rejects.toThrow(t("tasks.attachments.upload_failed"));
    vi.unstubAllGlobals();
  });

  it("menolak respons attachment yang tidak cocok dengan link pending", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue({
        ok: true,
        json: () =>
          Promise.resolve({
            attachment: {
              id: "attachment-1",
              workspace_id: "workspace-1",
              filename: "report.txt",
              url: "/wrong-link",
              content_type: "text/plain",
              size: 4,
              created_at: "2026-12-15T00:00:00Z",
            },
          }),
      }),
    );

    await expect(
      uploadTaskAttachment(
        "owner@example.com",
        "workspace-1",
        "attachment-1",
        new File(["data"], "report.txt", { type: "text/plain" }),
      ),
    ).rejects.toThrow(t("tasks.attachments.upload_failed"));
    vi.unstubAllGlobals();
  });

  it("listTasks memanggil GET /{username}/api/tasks", async () => {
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
    const data = await listTasks(USERNAME);
    expect(fetchMock).toHaveBeenCalledWith(
      `/${USERNAME}/api/tasks`,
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

    const archived = await listArchivedTasks(USERNAME);
    const settings = await getArchiveSettings(USERNAME);

    expect(archived.tasks).toEqual([]);
    expect(settings.settings.archive_after_days).toBe(7);
    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      `/${USERNAME}/api/tasks/archived`,
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      `/${USERNAME}/api/tasks/settings`,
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

    await updateArchiveSettings(USERNAME, 14);
    await archiveTask(USERNAME, "task/1", "ws-1");
    await restoreTask(USERNAME, "task/1", "ws-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/tasks/settings`,
      `/${USERNAME}/api/tasks/task%2F1/archive?workspace_id=ws-1`,
      `/${USERNAME}/api/tasks/task%2F1/restore?workspace_id=ws-1`,
    ]);
    expect(JSON.parse((fetchMock.mock.calls[0]?.[1] as RequestInit).body as string)).toEqual({
      archive_after_days: 14,
    });
    expect((fetchMock.mock.calls[1]?.[1] as RequestInit).method).toBe("POST");
    expect((fetchMock.mock.calls[2]?.[1] as RequestInit).method).toBe("POST");
    vi.unstubAllGlobals();
  });

  it("createTask mengirim body JSON ke /{username}/api/tasks", async () => {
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
    await createTask(USERNAME, "baru", "in_progress", "**Detail**");
    const call = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(call[0]).toBe(`/${USERNAME}/api/tasks`);
    const [, init] = call;
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body as string)).toEqual({
      title: "baru",
      status: "in_progress",
      details: "**Detail**",
    });
    vi.unstubAllGlobals();
  });

  it("createTask dengan parent mengirim parent_task_id tanpa mengirim status", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          task: {
            id: "subtask-1",
            title: "Subtask",
            details: "",
            status: "todo",
            position: 0,
            parent_task_id: "parent-1",
          },
        }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await createTask(
      USERNAME,
      "Subtask",
      "todo",
      "",
      "ws-1",
      "user-1",
      undefined,
      undefined,
      "parent-1",
    );

    const body = JSON.parse(
      (fetchMock.mock.calls[0]?.[1] as RequestInit).body as string,
    ) as Record<string, unknown>;
    expect(body).toEqual({
      title: "Subtask",
      details: "",
      workspace_id: "ws-1",
      assignee_id: "user-1",
      parent_task_id: "parent-1",
    });
    expect(body).not.toHaveProperty("status");
    vi.unstubAllGlobals();
  });

  it("createTask tanpa parent tidak mengirim parent_task_id", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ task: { id: "1" } }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await createTask(USERNAME, "Tugas biasa", "in_progress");

    const body = JSON.parse(
      (fetchMock.mock.calls[0]?.[1] as RequestInit).body as string,
    ) as Record<string, unknown>;
    expect(body).not.toHaveProperty("parent_task_id");
    expect(body.status).toBe("in_progress");
    vi.unstubAllGlobals();
  });

  it("updateTask dan deleteTask memakai /{username}/api/tasks/{id}", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({}),
    });
    vi.stubGlobal("fetch", fetchMock);
    await updateTask(USERNAME, "a/b", { status: "done", details: "Catatan tugas" });
    await deleteTask(USERNAME, "a/b");
    expect((fetchMock.mock.calls[0] as [string])[0]).toBe(
      `/${USERNAME}/api/tasks/a%2Fb`,
    );
    expect(JSON.parse((fetchMock.mock.calls[0] as [string, RequestInit])[1].body as string)).toEqual({
      status: "done",
      details: "Catatan tugas",
    });
    expect((fetchMock.mock.calls[1] as [string])[0]).toBe(
      `/${USERNAME}/api/tasks/a%2Fb`,
    );
    vi.unstubAllGlobals();
  });

  it("mengirim workspace_id untuk mutasi task yang membutuhkan lookup workspace", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({}),
    });
    vi.stubGlobal("fetch", fetchMock);
    await deleteTask(USERNAME, "task/1", "ws 1");
    expect((fetchMock.mock.calls[0] as [string])[0]).toBe(
      `/${USERNAME}/api/tasks/task%2F1?workspace_id=ws%201`,
    );
    vi.unstubAllGlobals();
  });

  it("CRUD grup memakai endpoint /{username}/api/tasks/groups", async () => {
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

    await createTaskGroup(USERNAME, "Review");
    await updateTaskGroup(USERNAME, "group-1", { name: "In Review", position: 2 });
    await deleteTaskGroup(USERNAME, "group-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/tasks/groups`,
      `/${USERNAME}/api/tasks/groups/group-1`,
      `/${USERNAME}/api/tasks/groups/group-1`,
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
    await expect(listTasks(USERNAME)).rejects.toThrow("wajib login");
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

    await listTasks(USERNAME, "ws 1");
    await createTask(
      USERNAME,
      "Tugas",
      "todo",
      "",
      "ws-1",
      "user-1",
      "2026-12-10T12:15:00Z",
      "2026-12-12T16:30:00Z",
    );
    await createTask(USERNAME, "Tanpa assignee", "todo", "", "ws-1", null, null, null);
    await updateTask(USERNAME, "task/1", {
      assignee_id: null,
      workspace_id: "ws-1",
      started_at: null,
    });

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/tasks?workspace_id=ws%201`,
      `/${USERNAME}/api/tasks`,
      `/${USERNAME}/api/tasks`,
      `/${USERNAME}/api/tasks/task%2F1`,
    ]);
    expect(
      JSON.parse((fetchMock.mock.calls[1]?.[1] as RequestInit).body as string),
    ).toEqual({
      title: "Tugas",
      status: "todo",
      details: "",
      workspace_id: "ws-1",
      started_at: "2026-12-10T12:15:00Z",
      due_date: "2026-12-12T16:30:00Z",
      assignee_id: "user-1",
    });
    expect(
      JSON.parse((fetchMock.mock.calls[2]?.[1] as RequestInit).body as string),
    ).toEqual({
      title: "Tanpa assignee",
      status: "todo",
      details: "",
      workspace_id: "ws-1",
      started_at: null,
      due_date: null,
      assignee_id: null,
    });
    expect(
      JSON.parse((fetchMock.mock.calls[3]?.[1] as RequestInit).body as string),
    ).toEqual({ assignee_id: null, workspace_id: "ws-1", started_at: null });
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

    await listWorkspaces(USERNAME);
    await createWorkspace(USERNAME, "Tim");
    await listWorkspaceMembers(USERNAME, "ws-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/workspaces`,
      `/${USERNAME}/api/workspaces`,
      `/${USERNAME}/api/workspaces/ws-1/members`,
    ]);
    expect(
      JSON.parse((fetchMock.mock.calls[1]?.[1] as RequestInit).body as string),
    ).toEqual({ name: "Tim" });
    vi.unstubAllGlobals();
  });

  it("menggunakan task id, workspace, cursor, dan root pagination untuk komentar", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ comments: [], next_cursor: "20" }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await listTaskComments(USERNAME, "sub/task", "ws 1");
    await listTaskComments(USERNAME, "sub/task", "ws 1", "20");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/tasks/sub%2Ftask/comments?workspace_id=ws+1&limit=20`,
      `/${USERNAME}/api/tasks/sub%2Ftask/comments?workspace_id=ws+1&limit=20&cursor=20`,
    ]);
    expect(fetchMock.mock.calls[0]?.[1]).toMatchObject({
      method: "GET",
      credentials: "include",
    });
    vi.unstubAllGlobals();
  });

  it("mengirim konteks root/reply dan mengedit atau menghapus komentar", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ comment: { id: "comment-1" } }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await createTaskComment(USERNAME, "subtask-1", "balasan", "ws-1", "root-1", "reply-1");
    await updateTaskComment(USERNAME, "subtask-1", "reply-1", "ubah", "ws-1");
    await deleteTaskComment(USERNAME, "subtask-1", "reply-1", "ws-1");

    expect(fetchMock.mock.calls.map(([path]) => path)).toEqual([
      `/${USERNAME}/api/tasks/subtask-1/comments`,
      `/${USERNAME}/api/tasks/subtask-1/comments/reply-1`,
      `/${USERNAME}/api/tasks/subtask-1/comments/reply-1?workspace_id=ws-1`,
    ]);
    expect(fetchMock.mock.calls.map(([, init]) => (init as RequestInit).method)).toEqual([
      "POST",
      "PATCH",
      "DELETE",
    ]);
    expect(
      JSON.parse((fetchMock.mock.calls[0]?.[1] as RequestInit).body as string),
    ).toEqual({
      workspace_id: "ws-1",
      body: "balasan",
      parent_comment_id: "root-1",
      reply_to_comment_id: "reply-1",
    });
    expect(
      JSON.parse((fetchMock.mock.calls[1]?.[1] as RequestInit).body as string),
    ).toEqual({ workspace_id: "ws-1", body: "ubah" });
    vi.unstubAllGlobals();
  });
});
