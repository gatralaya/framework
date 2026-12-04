import { describe, expect, it, vi } from "vitest";
import { createTask, listTasks } from "./api";

describe("tasks api", () => {
  it("listTasks memanggil GET /tasks", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve([{ id: "1", title: "t", done: false }]),
    });
    vi.stubGlobal("fetch", fetchMock);
    const data = await listTasks();
    expect(fetchMock).toHaveBeenCalledWith(
      "/tasks",
      expect.objectContaining({ method: "GET", credentials: "include" }),
    );
    expect(data).toHaveLength(1);
    vi.unstubAllGlobals();
  });

  it("createTask mengirim body JSON", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ id: "2", title: "baru", done: false }),
    });
    vi.stubGlobal("fetch", fetchMock);
    await createTask("baru");
    const call = fetchMock.mock.calls[0] as [string, RequestInit];
    const [, init] = call;
    expect(init.method).toBe("POST");
    expect(JSON.parse(init.body as string)).toEqual({ title: "baru" });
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
