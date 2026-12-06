import { useState } from "react";
import { t } from "../../../../modules/index/view/i18n";
import {
  MarkdownComposerModal,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";
import { taskComposerLabels } from "./taskComposerLabels";
import type { TaskStatus } from "../types";

type Props = {
  status: TaskStatus;
  loading: boolean;
  onAdd: (title: string, status: TaskStatus, details: string) => Promise<boolean>;
  onCancel: () => void;
};

export function TaskCreateModal({
  status,
  loading,
  onAdd,
  onCancel,
}: Props) {
  const [title, setTitle] = useState("");
  const [details, setDetails] = useState("");

  const saveTask = async ({ title: submittedTitle, content }: MarkdownComposerValue) => {
    const trimmedTitle = submittedTitle?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    if (!(await onAdd(trimmedTitle, status, content))) {
      throw new Error(t("tasks.error_create"));
    }
  };

  return (
    <MarkdownComposerModal
      id={`new-task-details-${status}`}
      open
      title={t("tasks.add_to_status", {
        status: t(`tasks.status.${status}`),
      })}
      closeLabel={t("tasks.add_modal_close")}
      titleField={{
        id: `new-task-title-${status}`,
        label: t("tasks.title_label"),
        placeholder: t("tasks.title_ph"),
        value: title,
        required: true,
        onChange: setTitle,
      }}
      value={details}
      onChange={setDetails}
      saveDisabled={loading || !title.trim()}
      labels={taskComposerLabels(t("tasks.add"), t("tasks.details_saving"), t("tasks.error_create"))}
      onSave={saveTask}
      onClose={onCancel}
    />
  );
}
