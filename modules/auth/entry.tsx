import { createRoot } from "react-dom/client";
import { AuthPage } from "./index";

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hydrasi");
}

createRoot(rootEl).render(<AuthPage />);
