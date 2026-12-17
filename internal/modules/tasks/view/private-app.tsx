import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { TaskLoadingSkeleton } from "./components/TaskLoadingSkeleton";

function TasksRouteLoading({ search }: PrivatePageProps) {
  const view = new URLSearchParams(search).get("view");
  const selectedView =
    view === "list" || view === "backlog" || view === "archive" ? view : "board";
  return (
    <div data-route-skeleton="tasks" className="space-y-4">
      <div className="mb-4 flex flex-col items-stretch justify-between gap-2.5 sm:flex-row sm:items-center sm:gap-3">
        <div className="flex gap-1">
          {[0, 1, 2].map((item) => (
            <div key={item} className="h-9 w-20 animate-pulse bg-slate-200 dark:bg-slate-800" />
          ))}
        </div>
      </div>
      <TaskLoadingSkeleton view={selectedView} announce={false} />
    </div>
  );
}

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/tasks",
      mount: "user",
      menuKey: "tasks",
      loadingFallback: TasksRouteLoading,
      load: async () => {
        const { TasksApp } = await import("./App");
        return {
          default: function TasksPage(props: PrivatePageProps) {
            return (
              <TasksApp
                onNavigate={props.navigate}
                setHeaderActions={props.setHeaderActions}
              />
            );
          },
        };
      },
      loadPanel: async () => {
        const { TaskManual } = await import("./components/TaskManual");
        return { default: TaskManual };
      },
    },
  ],
};
