import { createRoot } from "react-dom/client";
import { TasksPage } from "../App";
import { PageTitle, SiteShell } from "../../../../modules/index/view/shell";
import { t } from "../../../../modules/index/view/i18n";
import { SessionUserMenu } from "../../../../components/user-menu";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

createRoot(rootEl).render(
  <SiteShell
    title={<PageTitle>{t("app.menu.tasks")}</PageTitle>}
    headerTrailing={<SessionUserMenu />}
  >
    <TasksPage />
  </SiteShell>,
);
