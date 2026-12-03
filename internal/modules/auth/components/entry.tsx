import { createRoot } from "react-dom/client";
import { AuthPage } from "../app/App";
import { PageShell } from "../../../core/web/shell";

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
        Beranda
      </a>
    }
  >
    <AuthPage />
  </PageShell>
);
