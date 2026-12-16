import { createRoot } from "react-dom/client";
import { App, type Initial } from "./app/app";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

const existingData = (window as unknown as { __INITIAL_DATA__?: Initial })
  .__INITIAL_DATA__;
const rawInitialData = document.getElementById("initial-data")?.textContent?.trim();
const initialData = existingData ?? (rawInitialData ? JSON.parse(rawInitialData) : {});

createRoot(rootEl).render(<App initial={initialData} />);
