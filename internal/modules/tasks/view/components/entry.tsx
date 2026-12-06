import { createRoot } from "react-dom/client";
import { TasksApp } from "../App";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

createRoot(rootEl).render(<TasksApp />);
