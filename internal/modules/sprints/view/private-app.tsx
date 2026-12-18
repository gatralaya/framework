import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { SprintLoadingSkeleton } from "./components/SprintLoadingSkeleton";

function SprintsRouteLoading(_props: PrivatePageProps) {
  return (
    <div className="space-y-4">
      <div
        aria-hidden="true"
        data-route-skeleton="sprints"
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
      path: "/sprints",
      mount: "user",
      menuKey: "sprints",
      loadingFallback: SprintsRouteLoading,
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
  ],
};
