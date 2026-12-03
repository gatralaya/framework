import { createRoot } from "react-dom/client";
import { TasksPage } from "./App";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hydrasi");
}

createRoot(rootEl).render(<TasksPage />);
