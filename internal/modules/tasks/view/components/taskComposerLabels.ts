import { t } from "../../../../modules/index/view/i18n";
import type { MarkdownComposerLabels } from "../../../../components/markdown-composer";

export function taskComposerLabels(
  save: string,
  saving: string,
  saveErrorFallback: string,
): MarkdownComposerLabels {
  return {
    contentLabel: t("tasks.details_label"),
    placeholder: t("tasks.details_ph"),
    previewEmpty: t("tasks.preview_empty"),
    write: t("tasks.details_write"),
    preview: t("tasks.details_preview"),
    tabsLabel: t("tasks.details_view"),
    toolbarLabel: t("tasks.markdown_toolbar"),
    formats: {
      heading: t("tasks.markdown_heading"),
      bold: t("tasks.markdown_bold"),
      italic: t("tasks.markdown_italic"),
      quote: t("tasks.markdown_quote"),
      code: t("tasks.markdown_code"),
      link: t("tasks.markdown_link"),
      "unordered-list": t("tasks.markdown_unordered_list"),
      "ordered-list": t("tasks.markdown_ordered_list"),
      "task-list": t("tasks.markdown_task_list"),
    },
    cancel: t("tasks.details_cancel"),
    save,
    saving,
    saveErrorFallback,
  };
}
