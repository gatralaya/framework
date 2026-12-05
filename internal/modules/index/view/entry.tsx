import { createRoot } from "react-dom/client";
import { App } from "./app/app";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

const initialData = (window as any).__INITIAL_DATA__ || {};

createRoot(rootEl).render(<App initial={initialData} />);
