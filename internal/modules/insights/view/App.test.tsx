import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { InsightsApp } from "./App";

const api = vi.hoisted(() => ({
  getInsights: vi.fn(),
  listTaskGroups: vi.fn(),
  listWorkspaces: vi.fn(),
}));

vi.mock("./api", () => api);
vi.mock("../../../components/user-menu", () => ({
  useCurrentUser: () => [
    { id: "owner-id", email: "owner@example.com" },
    vi.fn(),
    false,
  ],
  UserMenu: () => null,
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  window.history.replaceState(null, "", "/insights");
});

describe("InsightsApp", () => {
  it("renders loading and loaded workspace metrics", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listTaskGroups.mockResolvedValue({
      groups: [{ id: "todo", name: "Todo" }, { id: "done", name: "Done" }],
    });
    api.getInsights.mockResolvedValue({
      snapshot: {
        active_total: 3,
        unassigned_total: 1,
        overdue_total: 1,
        status_counts: { todo: 2, done: 1 },
      },
      period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
      throughput: 2,
      cycle_median_seconds: 86400,
      cycle_task_count: 2,
      history_available: true,
      projection_updated_at: "2026-12-14T10:00:00Z",
    });

    render(<InsightsApp />);

    await waitFor(() => expect(api.getInsights).toHaveBeenCalled());
    expect(await screen.findByText("3")).toBeTruthy();
    expect(screen.getByText("Done")).toBeTruthy();
  });

  it("keeps the loading skeleton visible while workspaces are being fetched", async () => {
    let resolveWorkspaces!: (value: {
      workspaces: Array<{ id: string; name: string; type: "shared"; role: "owner" }>;
    }) => void;
    api.listWorkspaces.mockReturnValue(
      new Promise((resolve) => {
        resolveWorkspaces = resolve;
      }),
    );
    api.listTaskGroups.mockResolvedValue({ groups: [] });
    api.getInsights.mockResolvedValue({
      snapshot: {
        active_total: 3,
        unassigned_total: 1,
        overdue_total: 1,
        status_counts: {},
      },
      period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
      throughput: 2,
      cycle_median_seconds: 86400,
      cycle_task_count: 2,
      history_available: true,
    });

    render(<InsightsApp />);

    await waitFor(() => expect(api.listWorkspaces).toHaveBeenCalled());
    expect(screen.getByRole("status")).toBeTruthy();

    resolveWorkspaces({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });

    expect(await screen.findByText("3")).toBeTruthy();
    expect(screen.queryByRole("status")).toBeNull();
  });

  it("distinguishes an API error", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listTaskGroups.mockResolvedValue({ groups: [] });
    api.getInsights.mockRejectedValue(new Error("failed"));

    render(<InsightsApp />);

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("failed");
  });
});
