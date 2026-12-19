import { cleanup, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../app/view/i18n";
import { SprintVelocityPage } from "../../sprints/view/components/SprintMetricsPages";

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
  listWorkspaces: vi.fn(),
}));

vi.mock("../../sprints/view/api", () => api);

const user = { id: "owner-id", email: "owner@example.com" };
const workspace = { id: "workspace-1", name: "Team", type: "shared" as const, role: "owner" as const };

function report(points: Array<Record<string, unknown>>, includesSyntheticStarterActivity = false) {
  return {
    workspace_id: workspace.id,
    unit: "tasks",
    includes_synthetic_starter_activity: includesSyntheticStarterActivity,
    generated_at: "2026-12-18T00:00:00Z",
    points,
  };
}

function point({
  id,
  name,
  referenceDate,
  velocity,
  delayed = false,
  updatedAt = null,
}: {
  id: string;
  name: string;
  referenceDate: string;
  velocity: number | null;
  delayed?: boolean;
  updatedAt?: string | null;
}) {
  return {
    sprint: { id, name, start_date: "2026-12-01", end_date: referenceDate },
    reference_date: referenceDate,
    velocity,
    history_available: velocity !== null,
    history_available_from: null,
    projection_updated_at: updatedAt,
    projection_delayed: delayed,
  };
}

function renderVelocity(props: { search?: string; userLoading?: boolean } = {}) {
  return render(
    <SprintVelocityPage
      search={props.search ?? ""}
      user={user}
      userLoading={props.userLoading ?? false}
      pathname="/sprints/velocity"
      hash=""
      navigate={() => {}}
    />,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  testI18n.locale = "id";
  window.history.replaceState(null, "", "/insights/velocity");
});

describe("SprintVelocityPage", () => {
  it("renders a chart and textual table distinguishing zero, future, missing history, and freshness", async () => {
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getVelocity.mockResolvedValue(report([
      point({
        id: "zero",
        name: "Zero sprint",
        referenceDate: "2026-12-01",
        velocity: 0,
        updatedAt: "2026-12-02T10:00:00Z",
      }),
      point({
        id: "completed",
        name: "Completed sprint",
        referenceDate: "2026-12-08",
        velocity: 3,
      }),
      point({
        id: "future",
        name: "Upcoming sprint",
        referenceDate: "2099-12-31",
        velocity: null,
        delayed: true,
      }),
      point({
        id: "missing",
        name: "Unprojected sprint",
        referenceDate: "2020-12-31",
        velocity: null,
      }),
    ]));

    renderVelocity({ search: "?workspace=workspace-1" });

    const chart = await screen.findByRole("img", { name: t("insights.velocity.chart.label") });
    expect(chart.classList.contains("font-sans")).toBe(true);
    const sprintLabel = Array.from(chart.querySelectorAll("text")).find(
      (label) => label.textContent === "Upcoming sprint",
    );
    expect(sprintLabel).toBeTruthy();
    expect(sprintLabel?.hasAttribute("textLength")).toBe(false);
    expect(sprintLabel?.hasAttribute("lengthAdjust")).toBe(false);
    expect(screen.getByRole("heading", { name: t("insights.velocity.average.label") })).toBeTruthy();
    expect(screen.getByText(t("insights.velocity.average.basis", { count: "2" }))).toBeTruthy();
    expect(screen.getAllByText(/1,5/).length).toBeGreaterThan(0);
    expect(screen.getByTestId("velocity-average-line")).toBeTruthy();
    expect(screen.getAllByText(t("insights.velocity.average.chart_label", { value: "1,5" })).length).toBeGreaterThan(0);
    const table = screen.getByRole("table", { name: t("insights.velocity.table.caption") });
    expect(table.querySelectorAll("tbody tr")).toHaveLength(4);
    const zeroRow = within(table).getByRole("row", { name: /Zero sprint/ });
    const futureRow = within(table).getByRole("row", { name: /Upcoming sprint/ });
    const missingRow = within(table).getByRole("row", { name: /Unprojected sprint/ });
    expect(zeroRow.textContent).toContain(t("insights.velocity.status.available"));
    expect(zeroRow.textContent).toContain("0");
    expect(zeroRow.textContent).toContain(
      t("insights.velocity.projection_updated").split("{date}")[0],
    );
    expect(futureRow.textContent).toContain(t("insights.velocity.status.future"));
    expect(futureRow.textContent).toContain(t("insights.velocity.projection_delayed"));
    expect(futureRow.textContent).toContain("—");
    expect(missingRow.textContent).toContain(t("insights.velocity.status.history"));
    expect(missingRow.textContent).toContain("—");
    expect(screen.queryByText(t("insights.sample_data.disclosure"))).toBeNull();
  });

  it("shows unavailable average and omits the reference line when no sprint has velocity", async () => {
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getVelocity.mockResolvedValue(report([
      point({
        id: "future",
        name: "Upcoming sprint",
        referenceDate: "2099-12-31",
        velocity: null,
      }),
      point({
        id: "missing",
        name: "Unprojected sprint",
        referenceDate: "2020-12-31",
        velocity: null,
      }),
    ]));

    renderVelocity({ search: "?workspace=workspace-1" });

    expect(await screen.findByRole("heading", { name: t("insights.velocity.average.label") })).toBeTruthy();
    expect(screen.getByText(t("insights.velocity.average.basis", { count: "0" }))).toBeTruthy();
    expect(screen.queryByTestId("velocity-average-line")).toBeNull();
  });

  it("shows loading accessibly and then renders an empty sprint state", async () => {
    let resolveReport!: (value: ReturnType<typeof report>) => void;
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getVelocity.mockReturnValue(new Promise((resolve) => {
      resolveReport = resolve;
    }));

    renderVelocity();

    const loading = await screen.findByRole("status");
    expect(loading.getAttribute("aria-busy")).toBe("true");
    resolveReport(report([]));
    expect(await screen.findByText(t("insights.velocity.no_sprints"))).toBeTruthy();
    expect(screen.queryByRole("img")).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
  });

  it("shows API failures without leaving successful chart or table content", async () => {
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getVelocity.mockRejectedValue(new Error("velocity request failed"));

    renderVelocity();

    expect((await screen.findByRole("alert")).textContent).toContain("velocity request failed");
    expect(screen.queryByRole("img")).toBeNull();
    expect(screen.queryByRole("table")).toBeNull();
  });

  it("uses the header-selected workspace without rendering a duplicate selector", async () => {
    const secondWorkspace = { ...workspace, id: "workspace-2", name: "Another team" };
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace, secondWorkspace] });
    api.getVelocity.mockResolvedValue(report([]));

    renderVelocity({ search: "?workspace=workspace-2" });

    expect(await screen.findByText(t("insights.velocity.no_sprints"))).toBeTruthy();
    expect(api.getVelocity).toHaveBeenLastCalledWith(user.email, "workspace-2");
    expect(
      screen.queryByRole("button", { name: t("insights.velocity.workspace") }),
    ).toBeNull();
  });

  it.each(["id", "en"] as const)("localizes the velocity empty state in %s", async (locale) => {
    testI18n.locale = locale;
    api.listWorkspaces.mockResolvedValue({ workspaces: [] });

    renderVelocity();

    expect(await screen.findByText(t("insights.velocity.no_workspaces"))).toBeTruthy();
  });

  it.each(["id", "en"] as const)("localizes chart and history status in %s", async (locale) => {
    testI18n.locale = locale;
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getVelocity.mockResolvedValue(report([
      point({
        id: "future",
        name: "Upcoming sprint",
        referenceDate: "2099-12-31",
        velocity: null,
      }),
    ]));

    renderVelocity();

    expect(await screen.findByRole("img", { name: t("insights.velocity.chart.label") })).toBeTruthy();
    expect(screen.getByRole("heading", { name: t("insights.velocity.chart.title") })).toBeTruthy();
    expect(screen.getByRole("heading", { name: t("insights.velocity.table.title") })).toBeTruthy();
    expect(screen.getByText(t("insights.velocity.status.future"))).toBeTruthy();
  });

  it.each(["id", "en"] as const)("localizes the synthetic activity disclosure in %s", async (locale) => {
    testI18n.locale = locale;
    api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
    api.getVelocity.mockResolvedValue(report([
      point({
        id: "completed",
        name: "Completed sprint",
        referenceDate: "2026-12-01",
        velocity: 3,
      }),
    ], true));

    renderVelocity();

    expect(await screen.findByText(t("insights.sample_data.disclosure"))).toBeTruthy();
  });
});
