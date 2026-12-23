import type { PrivateAppContribution, PrivatePageProps } from "../../../components/private-app/contract";
import { MessagesLoadingSkeleton } from "./components/MessagesLoadingSkeleton";

function MessagesRouteLoading() {
  return <MessagesLoadingSkeleton announce={false} />;
}

export const privateAppContribution: PrivateAppContribution = {
  routes: [
    {
      path: "/messages",
      mount: "user",
      menuKey: "messages",
      loadingFallback: MessagesRouteLoading,
      load: async () => {
        const { MessagesApp } = await import("./App");
        return {
          default: function MessagesPage(props: PrivatePageProps) {
            return <MessagesApp user={props.user} />;
          },
        };
      },
      loadPanel: async () => {
        const { MessagesManual } = await import("./components/MessagesManual");
        return { default: MessagesManual };
      },
    },
  ],
};