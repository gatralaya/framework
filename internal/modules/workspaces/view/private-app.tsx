import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { WorkspacePageSkeleton } from "./components/WorkspacePageSkeleton";

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/workspaces",
      mount: "user",
      menuKey: "workspaces",
      loadingFallback: WorkspacePageSkeleton,
      load: async () => {
        const { WorkspacesApp } = await import("./App");
        return {
          default: function WorkspacesPage(props: PrivatePageProps) {
            return <WorkspacesApp onNavigate={props.navigate} />;
          },
        };
      },
      loadPanel: async () => {
        const { WorkspaceManual } = await import("./components/WorkspaceManual");
        return { default: WorkspaceManual };
      },
    },
  ],
};
