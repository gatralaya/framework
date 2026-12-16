import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { InsightsLoadingSkeleton } from "./components/InsightsLoadingSkeleton";

function InsightsRouteLoading(_props: PrivatePageProps) {
  return <InsightsLoadingSkeleton announce={false} />;
}

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/insights",
      mount: "user",
      menuKey: "insights",
      loadingFallback: InsightsRouteLoading,
      load: async () => {
        const { InsightsApp } = await import("./App");
        return {
          default: function InsightsPage({ search, user, userLoading }: PrivatePageProps) {
            return <InsightsApp search={search} user={user} userLoading={userLoading} />;
          },
        };
      },
      loadPanel: async () => {
        const { InsightsManual } = await import("./components/InsightsManual");
        return { default: InsightsManual };
      },
    },
  ],
};
