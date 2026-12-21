import type { PrivateAppContribution, PrivatePageProps } from "../../../components/private-app/contract";

function MessagesRouteLoading() {
  return <div data-route-skeleton="messages" className="p-4">Memuat pesan...</div>;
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