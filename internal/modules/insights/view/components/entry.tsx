import { createRoot } from "react-dom/client";
import { InsightsApp } from "../App";

const rootEl = document.getElementById("app");
if (!rootEl) throw new Error("elemen #app tidak tersedia untuk hidrasi");

createRoot(rootEl).render(<InsightsApp />);
