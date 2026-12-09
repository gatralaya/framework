import { t } from "../../../../modules/index/view/i18n";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import manual from "../../manual.md?raw";

export function TaskManual() {
  return (
    <section aria-label={t("tasks.manual.title")} className="p-4">
      <MarkdownPreview
        content={manual}
        emptyLabel={t("tasks.manual.empty")}
      />
    </section>
  );
}
