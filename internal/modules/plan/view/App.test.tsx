import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { t } from "../../index/view/i18n";
import * as api from "./api";
import { PlanApp } from "./App";
import type { Sprint, SprintTask, Workspace } from "./types";

vi.mock("../../../components/user-menu", () => ({
  useCurrentUser: () => [
    { id: "user-1", email: "owner@example.com" },
    null,
    false,
  ],
  UserMenu: () => null,
}));

vi.mock("../../index/view/shell", () => ({
  SiteShell: ({ children }: { children: React.ReactNode }) => (
    <div>{children}</div>
  ),
  PageTitle: ({ children }: { children: React.ReactNode }) => (
    <>{children}</>
  ),
}));

vi.mock("../../workspaces/view/components/WorkspacePills", () => ({
  WorkspacePills: () => null,
}));

vi.mock("./api", () => ({
  listWorkspaces: vi.fn(),
  listOverview: vi.fn(),
  assignTask: vi.fn(),
  updateTaskSchedule: vi.fn(),
  updateSprintSchedule: vi.fn(),
}));

const workspace: Workspace = {
  id: "workspace-1",
  name: "Workspace",
  type: "personal",
  role: "owner",
  created_at: "2026-12-01T00:00:00Z",
  updated_at: "2026-12-01T00:00:00Z",
};

const sprint: Sprint = {
  id: "sprint-1",
  workspace_id: workspace.id,
  name: "Sprint2",
  start_date: "2026-12-01",
  end_date: "2026-12-10",
};

const task: SprintTask = {
  id: "task-1",
  workspace_id: workspace.id,
  sprint_id: sprint.id,
  title: "Task A",
  status: "todo",
  started_at: "2026-12-02T00:00:00Z",
  due_date: "2026-12-05T00:00:00Z",
};

beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(api.listWorkspaces).mockResolvedValue({ workspaces: [workspace] });
  vi.mocked(api.listOverview).mockResolvedValue({
    sprints: [sprint],
    tasks: [task],
    workspace,
  });
  window.history.replaceState(
    null,
    "",
    "/owner@example.com/plan?workspace=workspace-1",
  );
});

afterEach(cleanup);

describe("PlanApp schedule rollback", () => {
  it("shows a timeline skeleton until the default workspace overview loads", async () => {
    window.history.replaceState(null, "", "/root@gatralaya.com/plan");
    let resolveWorkspaces!: (value: { workspaces: Workspace[] }) => void;
    let resolveOverview!: (value: {
      sprints: Sprint[];
      tasks: SprintTask[];
      workspace: Workspace;
    }) => void;
    vi.mocked(api.listWorkspaces).mockReturnValue(
      new Promise((resolve) => {
        resolveWorkspaces = resolve;
      }),
    );
    vi.mocked(api.listOverview).mockReturnValue(
      new Promise((resolve) => {
        resolveOverview = resolve;
      }),
    );

    render(<PlanApp />);

    const skeleton = screen.getByRole("status", { name: t("plan.loading") });
    expect(skeleton.getAttribute("aria-busy")).toBe("true");
    expect(skeleton.querySelector('[aria-hidden="true"]')?.children.length).toBeGreaterThan(0);
    expect(api.listOverview).not.toHaveBeenCalled();

    await act(async () => {
      resolveWorkspaces({ workspaces: [workspace] });
    });
    await waitFor(() => expect(api.listOverview).toHaveBeenCalled());
    expect(
      screen.getByRole("status", { name: t("plan.loading") }),
    ).toBeTruthy();

    await act(async () => {
      resolveOverview({ sprints: [sprint], tasks: [task], workspace });
    });
    expect(
      await screen.findByRole("grid", { name: t("plan.chart_label") }),
    ).toBeTruthy();
    expect(
      screen.queryByRole("status", { name: t("plan.loading") }),
    ).toBeNull();
  });

  it("restores task dates when update fails", async () => {
    vi.mocked(api.updateTaskSchedule).mockRejectedValue(
      new Error("save failed"),
    );
    render(<PlanApp />);

    fireEvent.click(
      await screen.findByRole("button", {
        name: t("plan.sprint_toggle", { name: sprint.name }),
      }),
    );
    const taskBar = await screen.findByRole("button", { name: /Task A:/ });
    const oldLabel = taskBar.getAttribute("aria-label");
    fireEvent.keyDown(taskBar, { key: "ArrowRight" });

    await screen.findByText("save failed");
    await waitFor(() => {
      expect(
        screen.getByRole("button", { name: /Task A:/ }).getAttribute("aria-label"),
      ).toBe(oldLabel);
    });
  });

  it("restores sprint dates when update fails", async () => {
    vi.mocked(api.updateSprintSchedule).mockRejectedValue(
      new Error("save failed"),
    );
    render(<PlanApp />);

    const sprintBar = await screen.findByRole("button", { name: /Sprint2:/ });
    const oldLabel = sprintBar.getAttribute("aria-label");
    fireEvent.keyDown(sprintBar, { key: "ArrowRight" });

    await screen.findByText("save failed");
    await waitFor(() => {
      expect(
        screen.getByRole("button", { name: /Sprint2:/ }).getAttribute("aria-label"),
      ).toBe(oldLabel);
    });
  });
});
