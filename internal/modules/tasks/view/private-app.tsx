import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { TaskLoadingPage } from "./components/TaskLoadingPage";

function TasksRouteLoading({ search }: PrivatePageProps) {
  const view = new URLSearchParams(search).get("view");
  const selectedView =
    view === "list" || view === "backlog" || view === "archive" ? view : "board";
  return (
    <div data-route-skeleton="tasks">
      <TaskLoadingPage view={selectedView} />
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
                user={props.user}
                userLoading={props.userLoading}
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
