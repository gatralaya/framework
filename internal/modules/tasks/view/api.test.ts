import { describe, expect, it, vi } from "vitest";
import {
  archiveTask,
  createTask,
  deleteTask,
  getArchiveSettings,
  listArchivedTasks,
  listTasks,
  restoreTask,
  updateArchiveSettings,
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
});
