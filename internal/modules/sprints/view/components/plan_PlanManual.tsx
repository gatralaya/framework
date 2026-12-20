import { getLang, t } from "../../../app/view/i18n";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import manualID from "../../manual/id/plan-manual.md?raw";
import manualEN from "../../manual/en/plan-manual.md?raw";

export function PlanManual() {
  return (
    <section aria-label={t("plan.manual.title")} className="p-4">
      <MarkdownPreview
        content={getLang() === "en" ? manualEN : manualID}
        emptyLabel={t("plan.manual.empty")}
        compact
      />
    </section>
  );
}
