import { getLang, t } from "../../../../modules/index/view/i18n";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import manualID from "../../manual/id/manual.md?raw";
import manualEN from "../../manual/en/manual.md?raw";

export function InsightsManual() {
  return (
    <section aria-label={t("insights.manual.title")} className="p-4">
      <MarkdownPreview
        content={getLang() === "en" ? manualEN : manualID}
        emptyLabel={t("insights.manual.empty")}
        compact
      />
    </section>
  );
}
