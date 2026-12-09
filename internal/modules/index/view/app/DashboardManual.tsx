import { getLang, t } from "../i18n";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import manualID from "../../manual/id/manual.md?raw";
import manualEN from "../../manual/en/manual.md?raw";

export function DashboardManual() {
  return (
    <section aria-label={t("index.manual.title")} className="p-4">
      <MarkdownPreview
        content={getLang() === "en" ? manualEN : manualID}
        emptyLabel={t("index.manual.empty")}
        compact
      />
    </section>
  );
}
