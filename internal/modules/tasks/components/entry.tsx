import { createRoot } from "react-dom/client";
import { TasksPage } from "../app/App";
import { PageShell } from "../../../core/web/shell";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hydrasi");
}

createRoot(rootEl).render(
  <PageShell>
    <TasksPage />
  </PageShell>
);
