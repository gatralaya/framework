import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { PlanLoadingSkeleton } from "./components/PlanLoadingSkeleton";

function PlanRouteLoading(_props: PrivatePageProps) {
  return <PlanLoadingSkeleton announce={false} />;
}

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/plan",
      mount: "user",
      menuKey: "plan",
      loadingFallback: PlanRouteLoading,
      load: async () => {
        const { PlanApp } = await import("./App");
        return {
          default: function PlanPage({ search }: PrivatePageProps) {
            return <PlanApp search={search} />;
          },
        };
      },
      loadPanel: async () => {
        const { PlanManual } = await import("./components/PlanManual");
        return { default: PlanManual };
      },
    },
  ],
};
