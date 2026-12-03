import { createRoot } from "react-dom/client";
import { App } from "./app";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hydrasi");
}

const initialData = (window as any).__INITIAL_DATA__ || {};

createRoot(rootEl).render(<App initial={initialData} />);
