import { describe, expect, it, vi } from "vitest";
import { createTask, deleteTask, listTasks, updateTask } from "./api";

describe("tasks api", () => {
  it("listTasks memanggil GET /api/tasks", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ tasks: [{ id: "1", title: "t", details: "", done: false }] }),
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

  it("createTask mengirim body JSON ke /api/tasks", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ id: "2", title: "baru", done: false }),
    });
    vi.stubGlobal("fetch", fetchMock);
    await createTask("baru");
    const call = fetchMock.mock.calls[0] as [string, RequestInit];
    expect(call[0]).toBe("/api/tasks");
    const [, init] = call;
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body as string)).toEqual({ title: "baru" });
    vi.unstubAllGlobals();
  });

  it("updateTask dan deleteTask memakai /api/tasks/{id}", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({}),
    });
    vi.stubGlobal("fetch", fetchMock);
    await updateTask("a/b", { done: true, details: "Catatan tugas" });
    await deleteTask("a/b");
    expect((fetchMock.mock.calls[0] as [string])[0]).toBe("/api/tasks/a%2Fb");
    expect(JSON.parse((fetchMock.mock.calls[0] as [string, RequestInit])[1].body as string)).toEqual({
      done: true,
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
