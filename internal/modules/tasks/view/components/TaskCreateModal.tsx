import { useState } from "react";
import { t } from "../../../../modules/app/view/i18n";
import {
  MarkdownComposerModal,
  type MarkdownComposerValue,
} from "../../../../components/markdown-composer";
import { TextField } from "../../../../components/text-field";
import { taskComposerLabels } from "./taskComposerLabels";
import { fromDateTimeLocalValue, type TaskStatus } from "../types";
import { uploadTaskAttachment } from "../api";

type Props = {
  status: TaskStatus;
  loading: boolean;
  workspaceID?: string;
  ownerNamespace?: string;
  initialTitle?: string;
  initialDetails?: string;
  onAdd: (
    title: string,
    status: TaskStatus,
    details: string,
    startedAt: string | null,
    dueDate: string | null,
  ) => Promise<boolean>;
  onCancel: () => void;
};

export function TaskCreateModal({
  status,
  loading,
  workspaceID = "",
  ownerNamespace = "",
  initialTitle = "",
  initialDetails = "",
  onAdd,
  onCancel,
}: Props) {
  const [title, setTitle] = useState(initialTitle);
  const [details, setDetails] = useState(initialDetails);
  const [startedAt, setStartedAt] = useState("");
  const [dueDate, setDueDate] = useState("");

  const saveTask = async ({ title: submittedTitle, content }: MarkdownComposerValue) => {
    const trimmedTitle = submittedTitle?.trim();
    if (!trimmedTitle) throw new Error(t("err.empty_title"));
    if (!(await onAdd(
      trimmedTitle,
      status,
      content,
      startedAt ? fromDateTimeLocalValue(startedAt) : null,
      dueDate ? fromDateTimeLocalValue(dueDate) : null,
    ))) {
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
      layout="task-main"
      closeLabel={t("tasks.add_modal_close")}
      titleField={{
        id: `new-task-title-${status}`,
        label: t("tasks.title_label"),
        placeholder: t("tasks.title_ph"),
        value: title,
        required: true,
        onChange: setTitle,
      }}
      fields={
        <div className="mb-3 grid gap-3 sm:grid-cols-2">
          <TextField
            id={`new-task-started-at-${status}`}
            type="datetime-local"
            step="1"
            label={t("tasks.started_at_label")}
            value={startedAt}
            onChange={(event) => setStartedAt(event.target.value)}
            controlClassName="h-9 text-sm shadow-none"
          />
          <TextField
            id={`new-task-due-date-${status}`}
            type="datetime-local"
            step="1"
            label={t("tasks.due_date_label")}
            value={dueDate}
            onChange={(event) => setDueDate(event.target.value)}
            controlClassName="h-9 text-sm shadow-none"
          />
        </div>
      }
      value={details}
      onChange={setDetails}
      saveDisabled={loading || !title.trim()}
      labels={taskComposerLabels(t("tasks.add"), t("tasks.details_saving"), t("tasks.error_create"))}
      attachment={
        workspaceID && ownerNamespace
          ? { workspaceID, ownerNamespace }
          : undefined
      }
      uploadAttachment={
        workspaceID && ownerNamespace
          ? (pending) =>
              uploadTaskAttachment(
                ownerNamespace,
                workspaceID,
                pending.id,
                pending.file,
              ).then(() => undefined)
          : undefined
      }
      onSave={saveTask}
      onClose={onCancel}
    />
  );
}
