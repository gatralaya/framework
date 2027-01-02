import { privateAppContribution as adminPrivateApp } from "../../../private/admin/view/private-app";
import { privateAppContribution as feedPrivateApp } from "../../../private/feed/view/private-app";
import { privateAppContribution as insightsPrivateApp } from "../../insights/view/private-app";
import { privateAppContribution as messagesPrivateApp } from "../../messages/view/private-app";
import { privateAppContribution as sprintsPrivateApp } from "../../sprints/view/private-app";
import { privateAppContribution as tasksPrivateApp } from "../../tasks/view/private-app";
import { privateAppContribution as usagePrivateApp } from "../../../private/usage/view/private-app";
import { privateAppContribution as whatsapp_botPrivateApp } from "../../../private/whatsapp-bot/view/private-app";
import { privateAppContribution as workspacesPrivateApp } from "../../workspaces/view/private-app";

import type { PrivateAppContribution, PrivateRouteRecord } from "../../../components/private-app/contract";

const builtInRoutes: PrivateRouteRecord[] = [
  { path: "/app", mount: "root", menuKey: "dashboard" },
  { path: "/app", mount: "user", menuKey: "dashboard" },
];

export const privateAppContributions: PrivateAppContribution[] = [adminPrivateApp,feedPrivateApp,insightsPrivateApp,messagesPrivateApp,sprintsPrivateApp,tasksPrivateApp,usagePrivateApp,whatsapp_botPrivateApp,workspacesPrivateApp].filter(Boolean);
export const privateRoutes: PrivateRouteRecord[] = [
  ...builtInRoutes,
  ...privateAppContributions.flatMap((contribution) => contribution.routes),
];
