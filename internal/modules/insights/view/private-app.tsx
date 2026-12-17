import type {
  PrivateAppContribution,
  PrivatePageProps,
} from "../../../components/private-app/contract";
import { InsightsLoadingSkeleton } from "./components/InsightsLoadingSkeleton";
import { SprintChartLoadingSkeleton } from "./components/SprintChartLoadingSkeleton";

function InsightsRouteLoading({ search }: PrivatePageProps) {
  const customPeriod = new URLSearchParams(search).get("preset") === "custom";
  return (
    <InsightsLoadingSkeleton announce={false} customPeriod={customPeriod} />
  );
}

function sprintChartRouteLoading() {
  return function SprintChartRouteLoading() {
    return (
      <div data-route-skeleton="burndown-burnup">
        <SprintChartLoadingSkeleton />
      </div>
    );
  };
}

async function loadInsightsManual() {
  const { InsightsManual } = await import("./components/InsightsManual");
  return { default: InsightsManual };
}

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/insights/sprints/burndown",
      mount: "user",
      menuKey: "burndown-burnup",
      loadingFallback: sprintChartRouteLoading(),
      load: async () => {
        const { SprintChartApp } = await import("./App");
        return {
          default: function SprintChartsPage({
            search,
            user,
            userLoading,
            setHeaderActions,
          }: PrivatePageProps) {
            return (
              <SprintChartApp
                search={search}
                user={user}
                userLoading={userLoading}
                setHeaderActions={setHeaderActions}
              />
            );
          },
        };
      },
      loadPanel: loadInsightsManual,
    },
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
      loadPanel: loadInsightsManual,
    },
  ],
};
