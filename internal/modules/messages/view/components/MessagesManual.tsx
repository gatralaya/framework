import { getLang, t } from "../../../../modules/app/view/i18n";
import { MarkdownPreview } from "../../../../components/markdown-composer/MarkdownPreview";
import manualID from "../../manual/id/manual.md?raw";
import manualEN from "../../manual/en/manual.md?raw";

export function MessagesManual() {
  return (
    <section aria-label={t("app.menu.messages")} className="p-4">
      <MarkdownPreview
        content={getLang() === "en" ? manualEN : manualID}
        emptyLabel={t("messages.header")}
        compact
      />
    </section>
  );
}