import { createRoot } from "react-dom/client";
import { DocsPage, type DocSection, type DocPage } from "../App";

type Initial = {
  lang: "id" | "en";
  sections: DocSection[];
  current: DocPage;
};

const rootEl = document.getElementById("app");
if (!rootEl) {
  throw new Error("elemen #app tidak tersedia untuk hidrasi");
}

const initial = (window as unknown as { __INITIAL_DATA__?: Initial }).__INITIAL_DATA__;
if (!initial?.current || !initial?.sections) {
  throw new Error("data awal docs tidak tersedia");
}

createRoot(rootEl).render(
  <DocsPage
    lang={initial.lang}
    sections={initial.sections}
    page={initial.current}
  />,
);
