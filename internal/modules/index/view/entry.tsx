import { createRoot } from "react-dom/client";
import { App, type Initial } from "./app/app";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

const initialData = (window as unknown as { __INITIAL_DATA__?: Initial })
  .__INITIAL_DATA__ ?? {};

createRoot(rootEl).render(<App initial={initialData} />);
