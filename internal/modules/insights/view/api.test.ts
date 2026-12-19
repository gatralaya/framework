import { afterEach, describe, expect, it, vi } from "vitest";
import {
  getVelocity,
  getSprintChart,
  listSprints,
  listWorkspaces,
  getSprintCompletion,
} from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("insights sprint chart api", () => {
  it("uses the workspace sprint and chart endpoints with credentials", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ sprints: [] }),
    });
    vi.stubGlobal("fetch", fetchMock);

    await listWorkspaces("owner@example.com");
    await listSprints("owner@example.com", "workspace/1");
    await getSprintChart("owner@example.com", "workspace/1", "sprint/1");
    await getVelocity("owner@example.com", "workspace/1");
    await getSprintCompletion("owner@example.com", "workspace/1");

    expect(fetchMock).toHaveBeenNthCalledWith(
      1,
      "/owner@example.com/api/workspaces",
      expect.objectContaining({ credentials: "include" }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      2,
      "/owner@example.com/api/sprints?workspace_id=workspace%2F1",
      expect.objectContaining({ credentials: "include" }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      3,
      "/owner@example.com/api/insights/sprints/sprint%2F1/chart?workspace_id=workspace%2F1",
      expect.objectContaining({ credentials: "include" }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      4,
      "/owner@example.com/api/insights/velocity?workspace_id=workspace%2F1",
      expect.objectContaining({ credentials: "include" }),
    );
    expect(fetchMock).toHaveBeenNthCalledWith(
      5,
      "/owner@example.com/api/insights/sprint-completion?workspace_id=workspace%2F1",
      expect.objectContaining({ credentials: "include" }),
    );
  });
});
