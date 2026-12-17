import { cleanup, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../app/view/i18n";
import { InsightsApp } from "./App";
import { InsightsLoadingSkeleton } from "./components/InsightsLoadingSkeleton";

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
  listWorkspaces: vi.fn(),
}));

vi.mock("./api", () => api);

const user = { id: "owner-id", email: "owner@example.com" };

function renderInsightsApp(props: {
  search?: string;
  user?: typeof user | null;
  userLoading?: boolean;
} = {}) {
  return render(
    <InsightsApp
      search={props.search}
      user={props.user === undefined ? user : props.user}
      userLoading={props.userLoading ?? false}
    />,
  );
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
  testI18n.locale = "id";
  window.history.replaceState(null, "", "/insights");
});

describe("InsightsApp", () => {
  it("renders a route skeleton with the same period controls and report structure", () => {
    const { container } = render(
      <InsightsLoadingSkeleton announce={false} />,
    );

    expect(container.querySelectorAll(".btn")).toHaveLength(4);
    expect(container.querySelectorAll(".card")).toHaveLength(8);
    expect(container.querySelector('[class*="aspect-[720/250]"]')).not.toBeNull();
  });

  it("renders loading and loaded workspace metrics", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.getInsights.mockResolvedValue({
      snapshot: {
        active_total: 3,
        unassigned_total: 1,
        overdue_total: 1,
        status_counts: { todo: 2, done: 1 },
      },
      groups: [{ id: "todo", name: "Todo" }, { id: "done", name: "Done" }],
      period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
      throughput: 2,
      throughput_by_day: [
        { bucket_date: "2026-12-12", throughput_count: 0 },
        { bucket_date: "2026-12-13", throughput_count: 1 },
        { bucket_date: "2026-12-14", throughput_count: 1 },
      ],
      cycle_median_seconds: 86400,
      cycle_task_count: 2,
      history_available: true,
      projection_updated_at: "2026-12-14T10:00:00Z",
    });

    renderInsightsApp();

    await waitFor(() => expect(api.getInsights).toHaveBeenCalled());
    expect(document.querySelector("[data-app-shell-main]")).toBeNull();
    expect(await screen.findByText("3")).toBeTruthy();
    expect(screen.getByText("Done")).toBeTruthy();
    expect(screen.getAllByText("Jumlah task selesai")).toHaveLength(1);
    expect(screen.getAllByText("Lama pengerjaan (nilai tengah)")).toHaveLength(1);
    expect(screen.getAllByText("1d 0h")).toHaveLength(1);
    expect(screen.getAllByText(t("insights.metrics.cycle_count", { count: "2" }))).toHaveLength(1);
    expect(screen.getByRole("img", { name: t("insights.chart.label") })).toBeTruthy();
    const table = screen.getByRole("table", { name: t("insights.chart.table_caption") });
    expect(table.querySelectorAll("tbody tr")).toHaveLength(3);
    expect(table.textContent).toContain("2026");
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
    api.getInsights.mockResolvedValue({
      snapshot: {
        active_total: 3,
        unassigned_total: 1,
        overdue_total: 1,
        status_counts: {},
      },
      groups: [],
      period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
      throughput: 2,
      throughput_by_day: [],
      cycle_median_seconds: 86400,
      cycle_task_count: 2,
      history_available: true,
    });

    const { rerender } = renderInsightsApp({ user: null, userLoading: true });

    expect(api.listWorkspaces).not.toHaveBeenCalled();

    rerender(<InsightsApp user={user} userLoading={false} />);

    await waitFor(() => expect(api.listWorkspaces).toHaveBeenCalled());
    const loadingStatus = screen.getByRole("status");
    expect(loadingStatus).toBeTruthy();
    const skeletonCards = loadingStatus.querySelectorAll(".card");
    expect(skeletonCards).toHaveLength(8);
    expect(loadingStatus.querySelectorAll(".btn")).toHaveLength(0);
    expect(Array.from(skeletonCards).every((card) => card.classList.contains("rounded-none"))).toBe(
      true,
    );
    expect(Array.from(skeletonCards).every((card) => (card as HTMLElement).style.borderRadius === "0px")).toBe(
      true,
    );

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
    api.getInsights.mockRejectedValue(new Error("failed"));

    renderInsightsApp();

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toContain("failed");
  });

  it("shows a separate state when throughput history is unavailable", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.getInsights.mockResolvedValue({
      snapshot: {
        active_total: 0,
        unassigned_total: 0,
        overdue_total: 0,
        status_counts: {},
      },
      groups: [],
      period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
      throughput: 0,
      throughput_by_day: [],
      cycle_median_seconds: 0,
      cycle_task_count: 0,
      history_available: false,
    });

    renderInsightsApp();
    expect(await screen.findByText(t("insights.history.not_available"))).toBeTruthy();
    expect(screen.getByText(t("insights.period.throughput_unavailable"))).toBeTruthy();
    expect(screen.queryByRole("img", { name: t("insights.chart.label") })).toBeNull();
  });

  it("shows all zero-value dates when history exists without throughput", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });
    api.getInsights.mockResolvedValue({
      snapshot: {
        active_total: 0,
        unassigned_total: 0,
        overdue_total: 0,
        status_counts: {},
      },
      groups: [],
      period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
      throughput: 0,
      throughput_by_day: Array.from({ length: 8 }, (_, index) => ({
        bucket_date: `2026-12-${String(index + 7).padStart(2, "0")}`,
        throughput_count: 0,
      })),
      cycle_median_seconds: 0,
      cycle_task_count: 0,
      history_available: true,
    });

    renderInsightsApp();
    expect(await screen.findByText(t("insights.chart.no_throughput"))).toBeTruthy();
    expect(screen.getByRole("img", { name: t("insights.chart.label") })).toBeTruthy();
    const table = screen.getByRole("table", { name: t("insights.chart.table_caption") });
    expect(table.querySelectorAll("tbody tr")).toHaveLength(8);
  });

  it("rejects custom periods longer than two years before requesting a report", async () => {
    window.history.replaceState(
      null,
      "",
      "/insights?workspace=workspace-1&preset=custom&start=2024-01-01&end=2026-01-02",
    );
    api.listWorkspaces.mockResolvedValue({
      workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
    });

    renderInsightsApp();

    expect(await screen.findByText(t("insights.period.too_long"))).toBeTruthy();
    expect(api.getInsights).not.toHaveBeenCalled();
  });

  it.each(["id", "en"] as const)(
    "shows synthetic starter disclosure only when the %s report includes it",
    async (locale) => {
      testI18n.locale = locale;
      api.listWorkspaces.mockResolvedValue({
        workspaces: [{ id: "workspace-1", name: "Team", type: "shared", role: "owner" }],
      });

      const report = {
        snapshot: {
          active_total: 0,
          unassigned_total: 0,
          overdue_total: 0,
          status_counts: {},
        },
        groups: [],
        period: { start: "2026-12-07T00:00:00Z", end: "2026-12-14T00:00:00Z", preset: "7d" },
        throughput: 5,
        throughput_by_day: [],
        cycle_median_seconds: 86400,
        cycle_task_count: 5,
        history_available: true,
      };

      api.getInsights.mockResolvedValue({
        ...report,
        includes_synthetic_starter_activity: true,
      });
      const { unmount } = renderInsightsApp();

      const disclosure =
        locale === "id"
          ? "Periode laporan ini mencakup data contoh sintetis pada jumlah task selesai dan lama pengerjaan."
          : "This report period includes synthetic sample data in throughput and cycle-time metrics.";
      expect(await screen.findByText(disclosure)).toBeTruthy();

      unmount();
      api.getInsights.mockResolvedValue({
        ...report,
        includes_synthetic_starter_activity: false,
      });
      renderInsightsApp();

      await waitFor(() => expect(api.getInsights).toHaveBeenCalledTimes(2));
      expect(screen.queryByText(disclosure)).toBeNull();
    },
  );
});
