import { getLang, t } from "../../../index/view/i18n";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import manualID from "../../manual/id/manual.md?raw";
import manualEN from "../../manual/en/manual.md?raw";

export function SprintManual() {
  return (
    <section aria-label={t("sprints.manual.title")} className="p-4">
      <MarkdownPreview
        content={getLang() === "en" ? manualEN : manualID}
        emptyLabel={t("sprints.manual.empty")}
        compact
      />
    </section>
  );
}
