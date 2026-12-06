import { useState } from "react";
import { t, getLang } from "../../../../modules/index/view/i18n";
import { Checkbox } from "../../../../components/checkbox";
import { CloseButton } from "../../../../components/close-button";
import {
  MarkdownComposerModal,
  type MarkdownComposerLabels,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";

export type TaskItem = {
  id: string;
  title: string;
  details: string;
  done: boolean;
  created_at: string;
  updated_at: string;
};

type Props = {
  items: TaskItem[];
  onToggle: (item: TaskItem) => void;
  onRemove: (id: string) => void;
  onUpdateTask: (
    item: TaskItem,
    updates: { title: string; details: string },
  ) => Promise<void>;
};

function formatCreatedAt(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "short",
    timeStyle: "short",
  }).format(new Date(value));
}

export function TaskList({ items, onToggle, onRemove, onUpdateTask }: Props) {
  const [selectedTask, setSelectedTask] = useState<TaskItem | null>(null);
  const [titleDraft, setTitleDraft] = useState("");
  const [detailsDraft, setDetailsDraft] = useState("");

  const openDetails = (item: TaskItem) => {
    setSelectedTask(item);
    setTitleDraft(item.title);
    setDetailsDraft(item.details);
  };

  const closeDetails = () => {
    setSelectedTask(null);
  };

  const saveTask = ({ title, content }: MarkdownComposerValue) => {
    if (!selectedTask) throw new Error(t("tasks.error_update"));
    const trimmedTitle = title?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    return onUpdateTask(selectedTask, { title: trimmedTitle, details: content });
  };

  const composerLabels: MarkdownComposerLabels = {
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
    save: t("tasks.details_save"),
    saving: t("tasks.details_saving"),
    saveErrorFallback: t("tasks.error_update"),
  };

  return (
    <>
      {items.length === 0 ? (
        <p className="py-5 text-center text-sm text-slate-500 dark:text-slate-400">
          {t("tasks.empty")}
        </p>
      ) : (
        <ul className="divide-y divide-slate-200/70 dark:divide-slate-800/70">
          {items.map((item) => {
            const createdAt = formatCreatedAt(item.created_at);
            return (
              <li key={item.id} className="-mx-2 px-2">
                <div className="flex items-start gap-3 py-2.5">
                  <Checkbox
                    checked={item.done}
                    onChange={() => onToggle(item)}
                    aria-label={item.title}
                    className="mt-0.5"
                  />
                  <button
                    type="button"
                    onClick={() => openDetails(item)}
                    aria-label={t("tasks.details_toggle", { title: item.title })}
                    aria-haspopup="dialog"
                    className="min-w-0 flex-1 text-left"
                  >
                    <span className="flex flex-wrap items-baseline gap-x-2 gap-y-0.5">
                      <span
                        className={`text-sm ${
                          item.done
                            ? "text-slate-400 line-through"
                            : "text-slate-700 dark:text-slate-200"
                        }`}
                      >
                        {item.title}
                      </span>
                      <time
                        dateTime={item.created_at}
                        className="text-xs text-slate-400 dark:text-slate-500"
                      >
                        {t("tasks.created_at", { date: createdAt })}
                      </time>
                    </span>
                    {item.details ? (
                      <span className="mt-1 block line-clamp-1 whitespace-pre-wrap text-xs text-slate-500 dark:text-slate-400">
                        {item.details}
                      </span>
                    ) : (
                      <span className="mt-0.5 block text-xs text-slate-400 dark:text-slate-500">
                        {t("tasks.details_add")}
                      </span>
                    )}
                  </button>
                  <CloseButton
                    onClick={() => onRemove(item.id)}
                    aria-label={t("tasks.delete_aria", { title: item.title })}
                    className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
                  />
                </div>
              </li>
            );
          })}
        </ul>
      )}
      <MarkdownComposerModal
        id={`task-details-${selectedTask?.id ?? "closed"}`}
        open={selectedTask !== null}
        title={t("tasks.edit_task")}
        description={
          selectedTask && (
            <time dateTime={selectedTask.created_at}>
              {t("tasks.created_at", {
                date: formatCreatedAt(selectedTask.created_at),
              })}
            </time>
          )
        }
        closeLabel={t("tasks.details_close", {
          title: selectedTask?.title ?? "",
        })}
        titleField={{
          id: `task-title-${selectedTask?.id ?? "closed"}`,
          label: t("tasks.title_label"),
          placeholder: t("tasks.title_ph"),
          value: titleDraft,
          required: true,
          onChange: setTitleDraft,
        }}
        value={detailsDraft}
        onChange={setDetailsDraft}
        saveDisabled={
          selectedTask === null ||
          !titleDraft.trim() ||
          (titleDraft === selectedTask.title && detailsDraft === selectedTask.details)
        }
        labels={composerLabels}
        onSave={saveTask}
        onClose={closeDetails}
      />
    </>
  );
}
