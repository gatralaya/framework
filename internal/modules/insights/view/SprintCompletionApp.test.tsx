import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../app/view/i18n";
import { SprintCompletionPage } from "../../sprints/view/components/SprintMetricsPages";

const testI18n = vi.hoisted(() => ({
  locale: "id" as "id" | "en",
}));

vi.mock("../../app/view/i18n", async () => {
  const id = await import("../../../../locales/id.json");
  const en = await import("../../../../locales/en.json");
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
  getInsights: vi.fn(),
  getVelocity: vi.fn(),
  getSprintCompletion: vi.fn(),
  listWorkspaces: vi.fn(),
}));

vi.mock("../../sprints/view/api", () => api);

const user = { id: "owner-id", email: "owner@example.com" };
const workspace = { id: "workspace-1", name: "Team", type: "shared" as const, role: "owner" as const };

function report(points: Array<Record<string, unknown>>) {
  return {
    workspace_id: workspace.id,
    unit: "tasks",
    generated_at: "2026-12-18T00:00:00Z",
    points,
  };
}

function point(overrides: Record<string, unknown>) {
  return {
    id: "sprint-1",
    name: "Sprint 1",
    start_date: "2026-12-01",
    end_date: "2026-12-10",
    reference_date: "2026-12-10",
    completed: 3,
    total_scope: 4,
    completion_rate: 75,
    history_available: true,
    history_available_from: "2026-12-01T00:00:00Z",
    projection_updated_at: "2026-12-10T10:00:00Z",
    projection_delayed: false,
    ...overrides,
  };
}

function renderApp() {
  return render(
    <SprintCompletionPage
      search="?workspace=workspace-1"
      user={user}
      userLoading={false}
      pathname="/sprints/completion"
      hash=""
      navigate={() => {}}
    />,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  testI18n.locale = "id";
  window.history.replaceState(null, "", "/insights/sprint-completion");
});

describe("SprintCompletionPage", () => {
  it("renders chart and table for zero, empty scope, future, missing history, and delayed data", async () => {
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getSprintCompletion.mockResolvedValue(report([
      point({ id: "zero", name: "Zero sprint", completed: 0, total_scope: 4, completion_rate: 0 }),
      point({ id: "empty", name: "Empty sprint", completed: 0, total_scope: 0, completion_rate: null, history_available: true }),
      point({ id: "future", name: "Future sprint", reference_date: "2099-12-31", end_date: "2099-12-31", completed: null, total_scope: null, completion_rate: null, history_available: false, projection_delayed: true }),
      point({ id: "missing", name: "Missing sprint", reference_date: "2020-12-31", end_date: "2020-12-31", completed: null, total_scope: null, completion_rate: null, history_available: false, history_available_from: null }),
    ]));

    renderApp();

    const chart = await screen.findByRole("img", { name: t("insights.completion.chart.label") });
    expect(chart.classList.contains("font-sans")).toBe(true);
    expect(screen.getByRole("heading", { name: t("insights.completion.chart.title") })).toBeTruthy();
    const table = screen.getByRole("table", { name: t("insights.completion.table.caption") });
    expect(table.querySelectorAll("tbody tr")).toHaveLength(4);
    expect(within(table).getByRole("row", { name: /Zero sprint/ }).textContent).toContain("0%");
    expect(within(table).getByRole("row", { name: /Empty sprint/ }).textContent).toContain(t("insights.completion.status.empty_scope"));
    expect(within(table).getByRole("row", { name: /Future sprint/ }).textContent).toContain(t("insights.completion.status.future"));
    expect(within(table).getByRole("row", { name: /Future sprint/ }).textContent).toContain(t("insights.completion.projection_delayed"));
    expect(within(table).getByRole("row", { name: /Missing sprint/ }).textContent).toContain(t("insights.completion.status.history"));
  });

  it("shows loading, empty sprint, API error, and localized empty workspace states", async () => {
    let resolveReport!: (value: ReturnType<typeof report>) => void;
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getSprintCompletion.mockReturnValue(new Promise((resolve) => { resolveReport = resolve; }));
    renderApp();
    const loading = await screen.findByRole("status");
    expect(loading.getAttribute("aria-busy")).toBe("true");
    resolveReport(report([]));
    expect(await screen.findByText(t("insights.completion.no_sprints"))).toBeTruthy();

    cleanup();
    api.getSprintCompletion.mockRejectedValue(new Error("completion request failed"));
    renderApp();
    expect((await screen.findByRole("alert")).textContent).toContain("completion request failed");

    cleanup();
    testI18n.locale = "en";
    api.listWorkspaces.mockResolvedValue({ workspaces: [] });
    renderApp();
    expect(await screen.findByText(t("insights.completion.no_workspaces"))).toBeTruthy();
  });

  it.each(["id", "en"] as const)("localizes the completion page in %s", async (locale) => {
    testI18n.locale = locale;
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getSprintCompletion.mockResolvedValue(report([
      point({ id: "future", name: "Upcoming sprint", reference_date: "2099-12-31", completed: null, total_scope: null, completion_rate: null, history_available: false }),
    ]));

    renderApp();
    expect(await screen.findByRole("img", { name: t("insights.completion.chart.label") })).toBeTruthy();
    expect(screen.getByText(t("insights.completion.status.future"))).toBeTruthy();
  });

  it("renders commitment reliability, scope changes, carryover, and metric status labels", async () => {
    testI18n.locale = "en";
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getSprintCompletion.mockResolvedValue(report([
      point({
        id: "ok",
        name: "Sprint A",
        initial_scope: 10,
        commitment_reliability: 80,
        scope_additions: 2,
        scope_removals: 1,
        carryover: 2,
        metrics_status: "available",
        commitment_reliability_status: "available",
      }),
      point({
        id: "empty-init",
        name: "Sprint B",
        initial_scope: 0,
        commitment_reliability: null,
        scope_additions: 3,
        scope_removals: 0,
        carryover: 0,
        metrics_status: "available",
        commitment_reliability_status: "empty_initial_scope",
      }),
      point({
        id: "missing-end",
        name: "Sprint C",
        end_date: null,
        initial_scope: null,
        commitment_reliability: null,
        scope_additions: null,
        scope_removals: null,
        carryover: null,
        metrics_status: "missing_end_date",
      }),
    ]));

    renderApp();
    expect(await screen.findByText("80%")).toBeTruthy();
    expect(screen.getByText(t("insights.completion.table.initial_scope"))).toBeTruthy();
    expect(screen.getByText(t("insights.completion.table.commitment_reliability"))).toBeTruthy();
    expect(screen.getByText(t("insights.completion.table.scope_additions"))).toBeTruthy();
    expect(screen.getByText(t("insights.completion.table.scope_removals"))).toBeTruthy();
    expect(screen.getByText(t("insights.completion.table.carryover"))).toBeTruthy();
    expect(screen.getByText(t("insights.completion.metrics.status.empty_initial_scope"))).toBeTruthy();
    expect(screen.getByText(t("insights.completion.metrics.status.missing_end_date"))).toBeTruthy();
  });
});
