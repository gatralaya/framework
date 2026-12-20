import { describe, expect, it, vi } from "vitest";
import { updateSprintSchedule, updateTaskSchedule } from "./plan_api";

describe("plan api", () => {
  it("sends task and sprint schedule updates without changing other fields", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ task: {}, sprint: {} }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await updateTaskSchedule(
      "owner@example.com",
      "workspace-1",
      "task/1",
      "2026-12-02T00:00:00Z",
      "2026-12-05T00:00:00Z",
    );
    await updateSprintSchedule(
      "owner@example.com",
      "workspace-1",
      "sprint/1",
      "2026-12-01",
      "2026-12-10",
    );

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/owner@example.com/api/tasks/task%2F1",
      expect.objectContaining({
        method: "PATCH",
        credentials: "include",
        body: JSON.stringify({
          workspace_id: "workspace-1",
          started_at: "2026-12-02T00:00:00Z",
          due_date: "2026-12-05T00:00:00Z",
        }),
      }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/owner@example.com/api/sprints/sprint%2F1?workspace_id=workspace-1",
      expect.objectContaining({
        method: "PATCH",
        credentials: "include",
        body: JSON.stringify({
          start_date: "2026-12-01",
          end_date: "2026-12-10",
        }),
      }),
    );
    vi.unstubAllGlobals();
  });
});
