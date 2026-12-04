import { createRoot } from "react-dom/client";
import { t } from "../../../../app/i18n";
import { AuthPage } from "../App";
import { PageShell } from "../../../../app/shell";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hydrasi");
}

createRoot(rootEl).render(
  <PageShell
    right={
      <a
        href="/"
        className="text-sm font-medium text-slate-600 hover:text-slate-900 dark:text-slate-300 dark:hover:text-white"
      >
        {t("common.home")}
      </a>
    }
  >
    <AuthPage />
  </PageShell>
);
