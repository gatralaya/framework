import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { SprintLoadingSkeleton } from "./components/SprintLoadingSkeleton";
import { PlanLoadingSkeleton } from "./components/plan_PlanLoadingSkeleton";

function SprintsRouteLoading({ skeletonKey = "sprints" }: PrivatePageProps & { skeletonKey?: string }) {
  return (
    <div className="space-y-4">
      <div
        aria-hidden="true"
        data-route-skeleton={skeletonKey}
        className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,14rem),1fr))] gap-3 rounded border border-slate-200 bg-white p-3 dark:border-slate-800 dark:bg-slate-950 sm:items-end sm:p-4"
        style={{ borderRadius: "4px" }}
      >
        <div className="h-9 animate-pulse bg-slate-200 dark:bg-slate-800" />
        <div className="h-9 animate-pulse bg-slate-200 dark:bg-slate-800" />
        <div className="h-9 animate-pulse bg-slate-200 dark:bg-slate-800" />
        <div className="h-9 w-24 animate-pulse bg-slate-200 dark:bg-slate-800" />
      </div>
      <SprintLoadingSkeleton />
    </div>
  );
}

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/sprints/plan",
      mount: "user",
      menuKey: "plan",
      loadingFallback: () => <PlanLoadingSkeleton announce={false} />,
      load: async () => {
        const { PlanApp } = await import("./plan_App");
        return {
          default: function PlanPage({ search }: PrivatePageProps) {
            return <PlanApp search={search} />;
          },
        };
      },
      loadPanel: async () => {
        const { PlanManual } = await import("./components/plan_PlanManual");
        return { default: PlanManual };
      },
    },
    {
      path: "/sprints",
      mount: "user",
      menuKey: "sprints-management",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="sprints-management" />,
      load: async () => {
        const { SprintsApp } = await import("./App");
        return {
          default: function SprintsPage({ search }: PrivatePageProps) {
            return <SprintsApp search={search} />;
          },
        };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
    {
      path: "/sprints/burndown",
      mount: "user",
      menuKey: "burndown-burnup",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="burndown-burnup" />,
      load: async () => {
        const { SprintChartApp } = await import("./components/SprintChartApp");
        return {
          default: function SprintBurndownPage(props: PrivatePageProps) {
            return <SprintChartApp {...props} />;
          },
        };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
    {
      path: "/sprints/velocity",
      mount: "user",
      menuKey: "sprints-velocity",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="sprints-velocity" />,
      load: async () => {
        const { SprintVelocityPage } = await import("./components/SprintMetricsPages");
        return {
          default: function SprintVelocityRoute(props: PrivatePageProps) {
            return <SprintVelocityPage {...props} />;
          },
        };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
    {
      path: "/sprints/completion",
      mount: "user",
      menuKey: "sprints-completion",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="sprints-completion" />,
      load: async () => {
        const { SprintCompletionPage } = await import("./components/SprintMetricsPages");
        return {
          default: function SprintCompletionRoute(props: PrivatePageProps) {
            return <SprintCompletionPage {...props} />;
          },
        };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
    {
      path: "/insights/sprints/burndown",
      mount: "user",
      menuKey: "burndown-burnup",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="burndown-burnup" />,
      load: async () => {
        const { SprintChartApp } = await import("./components/SprintChartApp");
        return { default: (props: PrivatePageProps) => <SprintChartApp {...props} /> };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
    {
      path: "/insights/velocity",
      mount: "user",
      menuKey: "insights-velocity",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="insights-velocity" />,
      load: async () => {
        const { SprintVelocityPage } = await import("./components/SprintMetricsPages");
        return { default: (props: PrivatePageProps) => <SprintVelocityPage {...props} /> };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
    {
      path: "/insights/sprint-completion",
      mount: "user",
      menuKey: "insights-sprint-completion",
      loadingFallback: (props) => <SprintsRouteLoading {...props} skeletonKey="insights-sprint-completion" />,
      load: async () => {
        const { SprintCompletionPage } = await import("./components/SprintMetricsPages");
        return { default: (props: PrivatePageProps) => <SprintCompletionPage {...props} /> };
      },
      loadPanel: async () => {
        const { SprintManual } = await import("./components/SprintManual");
        return { default: SprintManual };
      },
    },
  ],
};
