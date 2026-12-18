import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../app/view/i18n";
import { SprintChartApp } from "./SprintChartApp";

const testI18n = vi.hoisted(() => ({
  locale: "id" as "id" | "en",
}));

vi.mock("../../../app/view/i18n", async () => {
  const id = await import("../../../../../locales/id.json");
  const en = await import("../../../../../locales/en.json");
  return {
    getLang: () => testI18n.locale,
    t: (key: string, vars?: Record<string, string>) => {
      const dict = (testI18n.locale === "en" ? en.default : id.default) as Record<string, string>;
      let text = dict[key] ?? key;
      if (vars) {
        for (const [name, value] of Object.entries(vars)) {
          text = text.replace(`{${name}}`, value);
        }
      }
      return text;
    },
  };
});

const api = vi.hoisted(() => ({
  listWorkspaces: vi.fn(),
  listSprints: vi.fn(),
  getSprintChart: vi.fn(),
}));

vi.mock("../api", () => api);

const user = { id: "owner-id", email: "owner@example.com" };

function selectDropdownOption(label: string, option: string) {
  fireEvent.click(screen.getByRole("button", { name: label }));
  fireEvent.click(screen.getByRole("menuitemradio", { name: option }));
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  testI18n.locale = "id";
  window.history.replaceState(null, "", "/insights");
});

describe("SprintChartApp", () => {
  it("opens on Burndown and shows textual data for every daily point", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listSprints.mockResolvedValue({
      sprints: [{
        id: "sprint-1",
        workspace_id: "workspace-1",
        name: "December",
        start_date: "2026-12-01",
        end_date: "2026-12-03",
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      }],
    });
    api.getSprintChart.mockResolvedValue({
      sprint: {
        id: "sprint-1",
        name: "December",
        start_date: "2026-12-01",
        end_date: "2026-12-03",
      },
      period: {
        start: "2026-12-01T00:00:00Z",
        end: "2026-12-03T23:59:59Z",
      },
      unit: "tasks",
      history_available: true,
      includes_synthetic_starter_activity: true,
      history_available_from: "2026-12-02T00:00:00Z",
      projection_updated_at: "2026-12-03T10:00:00Z",
      points: [
        { bucket_date: "2026-12-01", remaining: null, completed: null, total_scope: null },
        { bucket_date: "2026-12-02", remaining: 2, completed: 0, total_scope: 2 },
        { bucket_date: "2026-12-03", remaining: 0, completed: 2, total_scope: 2 },
      ],
    });

    render(<SprintChartApp search="?workspace=workspace-1&sprint=sprint-1" user={user} userLoading={false} />);

    expect(screen.queryByRole("heading", {
      name: t("insights.sprint_chart.title"),
    })).toBeNull();
    expect(await screen.findByRole("img", { name: t("insights.sprint_chart.burndown.label") })).toBeTruthy();
    expect(screen.getByText(t("insights.sample_data.disclosure"))).toBeTruthy();
    expect(screen.queryByRole("img", { name: t("insights.sprint_chart.burnup.label") })).toBeNull();
    const tabs = screen.getByRole("tablist", { name: t("insights.sprint_chart.tabs") });
    expect(tabs.className).toContain("grid-cols-2");
    expect(tabs.className).toContain("bg-slate-100");
    const burndownTab = within(tabs).getByRole("tab", {
      name: t("insights.sprint_chart.burndown.title"),
    });
    expect(burndownTab.getAttribute("aria-selected")).toBe("true");
    expect(burndownTab.className).toContain("rounded");
    expect(burndownTab.className).toContain("bg-white");
    expect(within(tabs).getByRole("tab", { name: t("insights.sprint_chart.burnup.title") }).getAttribute("aria-selected")).toBe("false");
    expect(screen.getAllByText(t("insights.sprint_chart.remaining")).length).toBeGreaterThan(0);

    const workspaceLabel = t("insights.sprint_chart.workspace");
    const sprintLabel = t("insights.sprint_chart.sprint");
    const workspaceSelector = screen.getByRole("button", { name: workspaceLabel });
    const sprintSelector = screen.getByRole("button", { name: sprintLabel });
    expect(workspaceSelector.getAttribute("aria-haspopup")).toBe("menu");
    expect(sprintSelector.getAttribute("aria-haspopup")).toBe("menu");
    fireEvent.click(workspaceSelector);
    expect(
      within(screen.getByRole("menu", { name: workspaceLabel })).getByRole("menuitemradio", {
        name: "Team",
      }),
    ).toBeTruthy();
    fireEvent.click(sprintSelector);
    expect(
      within(screen.getByRole("menu", { name: sprintLabel })).getByRole("menuitemradio", {
        name: "December",
      }),
    ).toBeTruthy();

    const table = screen.getByRole("table", { name: t("insights.sprint_chart.table_caption") });
    expect(table.parentElement?.className).toContain("rounded");
    expect(table.querySelectorAll("tbody tr")).toHaveLength(3);
    expect(table.textContent).toContain(t("insights.sprint_chart.unavailable"));
    expect(table.textContent).toContain(t("insights.sprint_chart.completed"));
    expect(table.textContent).toContain(t("insights.sprint_chart.total_scope"));
  });

  it("switches tabs by click and keyboard while rendering only the active chart", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listSprints.mockResolvedValue({
      sprints: [{
        id: "sprint-1",
        workspace_id: "workspace-1",
        name: "December",
        start_date: "2026-12-01",
        end_date: "2026-12-01",
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      }],
    });
    api.getSprintChart.mockResolvedValue({
      sprint: { id: "sprint-1", name: "December", start_date: "2026-12-01", end_date: "2026-12-01" },
      period: { start: "2026-12-01T00:00:00Z", end: "2026-12-01T23:59:59Z" },
      unit: "tasks",
      history_available: true,
      includes_synthetic_starter_activity: false,
      history_available_from: "2026-12-01T00:00:00Z",
      projection_updated_at: null,
      points: [
        { bucket_date: "2026-12-01", remaining: 1, completed: 0, total_scope: 1 },
      ],
    });

    render(
      <SprintChartApp
        search="?workspace=workspace-1&sprint=sprint-1"
        user={user}
        userLoading={false}
      />,
    );

    const tablist = screen.getByRole("tablist", { name: t("insights.sprint_chart.tabs") });
    const burndown = within(tablist).getByRole("tab", { name: t("insights.sprint_chart.burndown.title") });
    const burnup = within(tablist).getByRole("tab", { name: t("insights.sprint_chart.burnup.title") });
    await screen.findByRole("img", { name: t("insights.sprint_chart.burndown.label") });
    expect(screen.queryByText(t("insights.sample_data.disclosure"))).toBeNull();

    fireEvent.keyDown(burndown, { key: "ArrowRight" });
    expect(burnup.getAttribute("aria-selected")).toBe("true");
    expect(document.activeElement).toBe(burnup);
    expect(screen.getByRole("img", { name: t("insights.sprint_chart.burnup.label") })).toBeTruthy();
    expect(screen.queryByRole("img", { name: t("insights.sprint_chart.burndown.label") })).toBeNull();

    fireEvent.click(burndown);
    expect(burndown.getAttribute("aria-selected")).toBe("true");
    expect(screen.getByRole("img", { name: t("insights.sprint_chart.burndown.label") })).toBeTruthy();
    expect(screen.queryByRole("img", { name: t("insights.sprint_chart.burnup.label") })).toBeNull();
  });

  it("shows an empty state when the selected workspace has no sprints", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listSprints.mockResolvedValue({ sprints: [] });

    render(<SprintChartApp search="?workspace=workspace-1" user={user} userLoading={false} />);

    await waitFor(() =>
      expect(
        screen
          .getAllByRole("status")
          .some((element) => element.textContent === t("insights.sprint_chart.no_sprints")),
      ).toBe(true),
    );
    expect(api.getSprintChart).not.toHaveBeenCalled();
  });

  it("shows history unavailable instead of a successful chart or zero", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listSprints.mockResolvedValue({
      sprints: [{
        id: "sprint-1",
        workspace_id: "workspace-1",
        name: "December",
        start_date: null,
        end_date: null,
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      }],
    });
    api.getSprintChart.mockResolvedValue({
      sprint: { id: "sprint-1", name: "December", start_date: null, end_date: null },
      period: { start: "2026-12-01T00:00:00Z", end: "2026-12-03T23:59:59Z" },
      unit: "tasks",
      history_available: false,
      includes_synthetic_starter_activity: false,
      history_available_from: null,
      projection_updated_at: null,
      points: [
        { bucket_date: "2026-12-01", remaining: null, completed: null, total_scope: null },
      ],
    });

    render(<SprintChartApp search="?workspace=workspace-1&sprint=sprint-1" user={user} userLoading={false} />);

    expect(await screen.findByText(t("insights.sprint_chart.history_unavailable"))).toBeTruthy();
    expect(screen.queryByRole("img")).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
  });

  it("renders a real zero as data and does not call it unavailable", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listSprints.mockResolvedValue({
      sprints: [{
        id: "sprint-1",
        workspace_id: "workspace-1",
        name: "December",
        start_date: "2026-12-01",
        end_date: "2026-12-01",
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      }],
    });
    api.getSprintChart.mockResolvedValue({
      sprint: { id: "sprint-1", name: "December", start_date: "2026-12-01", end_date: "2026-12-01" },
      period: { start: "2026-12-01T00:00:00Z", end: "2026-12-01T23:59:59Z" },
      unit: "tasks",
      history_available: true,
      includes_synthetic_starter_activity: false,
      history_available_from: "2026-12-01T00:00:00Z",
      projection_updated_at: null,
      points: [
        { bucket_date: "2026-12-01", remaining: 0, completed: 0, total_scope: 0 },
      ],
    });

    render(<SprintChartApp search="?workspace=workspace-1&sprint=sprint-1" user={user} userLoading={false} />);

    expect(await screen.findByRole("img", { name: t("insights.sprint_chart.burndown.label") })).toBeTruthy();
    const table = screen.getByRole("table", { name: t("insights.sprint_chart.table_caption") });
    expect(table.textContent).not.toContain(t("insights.sprint_chart.unavailable"));
    expect(table.textContent).toContain("0");
  });

  it("distinguishes an API failure and does not render chart content", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.listSprints.mockResolvedValue({
      sprints: [{
        id: "sprint-1",
        workspace_id: "workspace-1",
        name: "December",
        start_date: null,
        end_date: null,
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      }],
    });
    api.getSprintChart.mockRejectedValue(new Error("failed"));

    render(<SprintChartApp search="?workspace=workspace-1&sprint=sprint-1" user={user} userLoading={false} />);

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("failed");
    expect(screen.queryByRole("img")).toBeNull();
  });

  it("clears retained IDs and downstream results when workspace loading fails", async () => {
    api.listWorkspaces.mockRejectedValue(new Error("workspace list failed"));
    api.listSprints.mockResolvedValue({
      sprints: [{
        id: "sprint-1",
        workspace_id: "workspace-1",
        name: "December",
        start_date: null,
        end_date: null,
        created_at: "2026-12-01T00:00:00Z",
        updated_at: "2026-12-01T00:00:00Z",
      }],
    });
    api.getSprintChart.mockResolvedValue({
      sprint: { id: "sprint-1", name: "December", start_date: null, end_date: null },
      period: { start: "2026-12-01T00:00:00Z", end: "2026-12-03T23:59:59Z" },
      unit: "tasks",
      history_available: true,
      includes_synthetic_starter_activity: false,
      history_available_from: null,
      projection_updated_at: null,
      points: [
        { bucket_date: "2026-12-01", remaining: 0, completed: 0, total_scope: 0 },
      ],
    });

    render(<SprintChartApp search="?workspace=workspace-1&sprint=sprint-1" user={user} userLoading={false} />);

    expect((await screen.findByRole("alert")).textContent).toContain("workspace list failed");
    expect(api.listSprints).not.toHaveBeenCalled();
    expect(api.getSprintChart).not.toHaveBeenCalled();
    expect(screen.queryByRole("img")).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
  });

  it("does not keep a successful report beside a sprint-list error", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [
        { id: "workspace-1", name: "Team 1", type: "shared", role: "owner" },
        { id: "workspace-2", name: "Team 2", type: "shared", role: "owner" },
      ],
    });
    api.listSprints.mockImplementation((_email: string, workspaceID: string) => {
      if (workspaceID === "workspace-2") return Promise.reject(new Error("sprint list failed"));
      return Promise.resolve({
        sprints: [{
          id: "sprint-1",
          workspace_id: "workspace-1",
          name: "December",
          start_date: "2026-12-01",
          end_date: "2026-12-03",
          created_at: "2026-12-01T00:00:00Z",
          updated_at: "2026-12-01T00:00:00Z",
        }],
      });
    });
    api.getSprintChart.mockResolvedValue({
      sprint: { id: "sprint-1", name: "December", start_date: "2026-12-01", end_date: "2026-12-03" },
      period: { start: "2026-12-01T00:00:00Z", end: "2026-12-03T23:59:59Z" },
      unit: "tasks",
      history_available: true,
      includes_synthetic_starter_activity: false,
      history_available_from: null,
      projection_updated_at: null,
      points: [
        { bucket_date: "2026-12-01", remaining: 1, completed: 0, total_scope: 1 },
      ],
    });

    render(<SprintChartApp search="?workspace=workspace-1&sprint=sprint-1" user={user} userLoading={false} />);
    expect(await screen.findByRole("img", { name: t("insights.sprint_chart.burndown.label") })).toBeTruthy();

    selectDropdownOption(t("insights.sprint_chart.workspace"), "Team 2");

    expect(await screen.findByText("sprint list failed")).toBeTruthy();
    expect(screen.queryByRole("img")).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
  });

  it.each(["empty", "error"] as const)(
    "clears a chart error when switching to a workspace with a sprint-list %s state",
    async (nextState) => {
      api.listWorkspaces.mockResolvedValue({
        workspaces: [
          { id: "workspace-1", name: "Team 1", type: "shared", role: "owner" },
          { id: "workspace-2", name: "Team 2", type: "shared", role: "owner" },
        ],
      });
      api.listSprints.mockImplementation((_email: string, selectedWorkspaceID: string) => {
        if (selectedWorkspaceID === "workspace-1") {
          return Promise.resolve({
            sprints: [{
              id: "sprint-1",
              workspace_id: "workspace-1",
              name: "December",
              start_date: null,
              end_date: null,
              created_at: "2026-12-01T00:00:00Z",
              updated_at: "2026-12-01T00:00:00Z",
            }],
          });
        }
        return nextState === "empty"
          ? Promise.resolve({ sprints: [] })
          : Promise.reject(new Error("sprint list failed"));
      });
      api.getSprintChart.mockRejectedValue(new Error("chart failed"));

      render(
        <SprintChartApp
          search="?workspace=workspace-1&sprint=sprint-1"
          user={user}
          userLoading={false}
        />,
      );

      expect((await screen.findByRole("alert")).textContent).toContain("chart failed");
      selectDropdownOption(t("insights.sprint_chart.workspace"), "Team 2");

      if (nextState === "empty") {
        await waitFor(() =>
          expect(
            screen
              .getAllByRole("status")
              .some((element) => element.textContent === t("insights.sprint_chart.no_sprints")),
          ).toBe(true),
        );
        expect(screen.queryByRole("alert")).toBeNull();
      } else {
        expect(await screen.findByText("sprint list failed")).toBeTruthy();
        expect(screen.getAllByRole("alert")).toHaveLength(1);
      }
      expect(screen.queryByText("chart failed")).toBeNull();
    },
  );

  it("ignores a chart failure that arrives after changing to a workspace without a sprint", async () => {
    let rejectChartRequest: (error: Error) => void = () => {};
    api.listWorkspaces.mockResolvedValue({
      workspaces: [
        { id: "workspace-1", name: "Team 1", type: "shared", role: "owner" },
        { id: "workspace-2", name: "Team 2", type: "shared", role: "owner" },
      ],
    });
    api.listSprints.mockImplementation((_email: string, selectedWorkspaceID: string) =>
      Promise.resolve({
        sprints: selectedWorkspaceID === "workspace-1"
          ? [{
              id: "sprint-1",
              workspace_id: "workspace-1",
              name: "December",
              start_date: null,
              end_date: null,
              created_at: "2026-12-01T00:00:00Z",
              updated_at: "2026-12-01T00:00:00Z",
            }]
          : [],
      }),
    );
    api.getSprintChart.mockReturnValue(
      new Promise((_resolve, reject) => {
        rejectChartRequest = reject;
      }),
    );

    render(
      <SprintChartApp
        search="?workspace=workspace-1&sprint=sprint-1"
        user={user}
        userLoading={false}
      />,
    );
    await waitFor(() => expect(api.getSprintChart).toHaveBeenCalledOnce());

    selectDropdownOption(t("insights.sprint_chart.workspace"), "Team 2");
    await waitFor(() =>
      expect(
        screen
          .getAllByRole("status")
          .some((element) => element.textContent === t("insights.sprint_chart.no_sprints")),
      ).toBe(true),
    );
    rejectChartRequest(new Error("stale chart failed"));
    await Promise.resolve();

    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.queryByText("stale chart failed")).toBeNull();
  });

  it.each(["id", "en"] as const)("localizes the chart page in %s", async (locale) => {
    testI18n.locale = locale;
    api.listWorkspaces.mockResolvedValue({ workspaces: [] });

    render(<SprintChartApp user={user} userLoading={false} />);

    expect(await screen.findByText(t("insights.sprint_chart.no_workspaces"))).toBeTruthy();
  });
});
