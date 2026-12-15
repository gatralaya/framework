import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type ReactNode,
} from "react";
import { Button } from "../button";
import { Modal } from "../modal";
import { TextField } from "../text-field";
import {
  MarkdownComposer,
  type MarkdownComposerLabels,
} from "./MarkdownComposer";
import {
  MAX_ATTACHMENT_BYTES,
  createPendingAttachment,
  removeAttachmentMarkdown,
  removeAttachmentsMarkdown,
  type MarkdownComposerAttachmentContext,
  type PendingAttachment,
} from "./attachments";

export type MarkdownComposerValue = {
  content: string;
  title?: string;
};

export type MarkdownComposerTitleField = {
  id: string;
  label: string;
  placeholder: string;
  value: string;
  required?: boolean;
  onChange: (value: string) => void;
};

type Props = {
  id: string;
  open: boolean;
  title: string;
  layout?: "default" | "task-main";
  detailView?: {
    content: ReactNode;
    viewLabel: string;
    editLabel: string;
    initialTab?: "view" | "edit";
  };
  leading?: ReactNode;
  description?: ReactNode;
  fields?: ReactNode;
  afterForm?: ReactNode;
  persistentContent?: ReactNode;
  closeLabel: string;
  titleField?: MarkdownComposerTitleField;
  value: string;
  onChange: (value: string) => void;
  initialPreview?: boolean;
  saveDisabled?: boolean;
  saveDisabledMessage?: string;
  labels: MarkdownComposerLabels;
  attachment?: MarkdownComposerAttachmentContext;
  uploadAttachment?: (attachment: PendingAttachment) => Promise<void>;
  onSave: (value: MarkdownComposerValue) => Promise<void>;
  onClose: () => void;
};

export function MarkdownComposerModal({
  id,
  open,
  title,
  layout = "default",
  detailView,
  leading,
  description,
  fields,
  afterForm,
  persistentContent,
  closeLabel,
  titleField,
  value,
  onChange,
  initialPreview = false,
  saveDisabled = false,
  saveDisabledMessage,
  labels,
  attachment,
  uploadAttachment,
  onSave,
  onClose,
}: Props) {
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState("");
  const [attachmentError, setAttachmentError] = useState("");
  const [pendingAttachments, setPendingAttachments] = useState<
    PendingAttachment[]
  >([]);
  const pendingAttachmentsRef = useRef<PendingAttachment[]>([]);
  const uploadedAttachmentIDsRef = useRef(new Set<string>());
  const [editing, setEditing] = useState(false);
  const hasDetailView = detailView !== undefined;
  const initialEditing =
    !hasDetailView || detailView?.initialTab === "edit";
  const viewing = hasDetailView && !editing;

  const releaseAttachments = (attachments: PendingAttachment[]) => {
    attachments.forEach((item) => {
      if (item.previewURL && typeof URL.revokeObjectURL === "function") {
        URL.revokeObjectURL(item.previewURL);
      }
    });
  };

  const clearPendingAttachments = useCallback(() => {
    releaseAttachments(pendingAttachmentsRef.current);
    pendingAttachmentsRef.current = [];
    uploadedAttachmentIDsRef.current.clear();
    setPendingAttachments([]);
  }, []);

  const discardPendingAttachments = useCallback(() => {
    const attachments = pendingAttachmentsRef.current;
    if (attachments.length > 0) {
      onChange(removeAttachmentsMarkdown(value, attachments));
    }
    clearPendingAttachments();
  }, [clearPendingAttachments, onChange, value]);

  useEffect(() => {
    if (open) {
      setSaveError("");
      setAttachmentError("");
      return;
    }
    discardPendingAttachments();
  }, [discardPendingAttachments, open]);

  useEffect(() => {
    setEditing(initialEditing);
  }, [open, initialEditing]);

  useEffect(
    () => () => {
      releaseAttachments(pendingAttachmentsRef.current);
    },
    [],
  );

  const close = () => {
    setSaveError("");
    setAttachmentError("");
    discardPendingAttachments();
    onClose();
  };

  const save = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    setSaving(true);
    setSaveError("");
    try {
      for (const pending of pendingAttachmentsRef.current) {
        if (
          !uploadAttachment ||
          uploadedAttachmentIDsRef.current.has(pending.id)
        ) {
          continue;
        }
        await uploadAttachment(pending);
        uploadedAttachmentIDsRef.current.add(pending.id);
      }
      const saveValue: MarkdownComposerValue = { content: value };
      if (titleField) saveValue.title = titleField.value;
      await onSave(saveValue);
      clearPendingAttachments();
      setSaveError("");
      onClose();
    } catch (error: unknown) {
      setSaveError(
        error instanceof Error ? error.message : labels.saveErrorFallback,
      );
    } finally {
      setSaving(false);
    }
  };

  const addAttachments = (
    files: File[],
    _selection: { start: number; end: number },
    source: "drop" | "picker" | "paste",
  ) => {
    if (!attachment) return [];
    const rejected = files.filter(
      (file) => file.size > MAX_ATTACHMENT_BYTES,
    );
    const accepted = files
      .filter((file) => file.size <= MAX_ATTACHMENT_BYTES)
      .map((file) => createPendingAttachment(file, attachment));
    const next = [...pendingAttachmentsRef.current, ...accepted];
    pendingAttachmentsRef.current = next;
    setPendingAttachments(next);
    setAttachmentError(
      rejected.length > 0 && labels.attachments
        ? rejected
            .map((file) =>
              labels.attachments?.tooLarge.replace("{name}", file.name),
            )
            .join(" ")
        : "",
    );
    void source;
    return accepted;
  };

  const removeAttachment = (pending: PendingAttachment) => {
    const next = pendingAttachmentsRef.current.filter(
      (item) => item.id !== pending.id,
    );
    pendingAttachmentsRef.current = next;
    setPendingAttachments(next);
    uploadedAttachmentIDsRef.current.delete(pending.id);
    releaseAttachments([pending]);
    onChange(removeAttachmentMarkdown(value, pending.target));
  };

  const attachmentEnabled =
    attachment && labels.attachments
      ? {
          pending: pendingAttachments,
          onAddFiles: addAttachments,
          onRemove: removeAttachment,
        }
      : undefined;

  const editContent = (
    <>
      <form id={`${id}-form`} onSubmit={save}>
        <div className="px-3 py-3 sm:px-4">
          {titleField && (
            <TextField
              id={titleField.id}
              label={titleField.label}
              value={titleField.value}
              onChange={(event) => titleField.onChange(event.target.value)}
              placeholder={titleField.placeholder}
              required={titleField.required}
              disabled={saving}
              className="mb-3"
              controlClassName="h-9 text-sm shadow-none"
            />
          )}
          {fields}
          <MarkdownComposer
            key={`${id}-${open}`}
            id={id}
            value={value}
            onChange={onChange}
            labels={labels}
            initialPreview={initialPreview}
            disabled={saving}
            attachment={attachmentEnabled}
          />
          {attachmentError && (
            <p
              role="alert"
              className="mt-2 text-sm text-red-600 dark:text-red-400"
            >
              {attachmentError}
            </p>
          )}
          {saveError && (
            <p
              role="alert"
              className="mt-2 text-sm text-red-600 dark:text-red-400"
            >
              {saveError}
            </p>
          )}
        </div>
      </form>
      {afterForm && <div className="px-3 pb-4 sm:px-4">{afterForm}</div>}
    </>
  );

  return (
    <Modal
      open={open}
      title={title}
      size="wide"
      layout={layout}
      leading={leading}
      titleAction={
        detailView ? (
          <button
            type="button"
            aria-controls={`${id}-${viewing ? "edit" : "view"}-panel`}
            aria-pressed={!viewing}
            disabled={saving}
            onClick={() => setEditing((current) => !current)}
            className="mt-0.5 shrink-0 self-start rounded-sm bg-slate-800 px-1.5 py-0.5 text-[10px] leading-4 font-medium text-slate-100 transition-colors hover:bg-slate-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-slate-100 dark:text-slate-900 dark:hover:bg-white"
          >
            {viewing ? detailView.editLabel : detailView.viewLabel}
          </button>
        ) : undefined
      }
      description={description}
      closeLabel={closeLabel}
      closeDisabled={saving}
      onClose={close}
    >
      <div className="flex min-h-full flex-col">
        {detailView ? (
          <>
            <div
              role="tabpanel"
              id={`${id}-view-panel`}
              aria-label={detailView.viewLabel}
              hidden={!viewing}
              className="px-3 py-3 sm:px-4"
            >
              {open && viewing && detailView.content}
            </div>
            <div
              role="tabpanel"
              id={`${id}-edit-panel`}
              aria-label={detailView.editLabel}
              hidden={viewing}
            >
              {!viewing && editContent}
            </div>
          </>
        ) : (
          editContent
        )}
        {persistentContent && (
          <div className="px-3 pb-4 sm:px-4">{persistentContent}</div>
        )}
        {!viewing && (
          <footer className="sticky bottom-0 mt-auto grid grid-cols-2 gap-2 border-t border-slate-200 bg-white px-3 py-2 pb-[calc(0.5rem+env(safe-area-inset-bottom))] dark:border-slate-800 dark:bg-slate-900 sm:flex sm:justify-end sm:px-4 sm:pb-2">
            {saveDisabled && saveDisabledMessage && !saving && (
              <p
                role="status"
                className="col-span-2 mr-auto text-xs text-slate-500 sm:col-span-1 dark:text-slate-400"
              >
                {saveDisabledMessage}
              </p>
            )}
            <Button
              variant="bare"
              disabled={saving}
              onClick={close}
              className="h-10 whitespace-nowrap px-3 py-1.5 text-sm text-slate-500 transition hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 disabled:opacity-50 sm:h-auto dark:text-slate-400 dark:hover:text-white"
            >
              {labels.cancel}
            </Button>
            <Button
              type="submit"
              form={`${id}-form`}
              disabled={saving || saveDisabled}
              className="h-10 whitespace-nowrap px-3 py-1.5 text-sm sm:h-auto"
            >
              {saving ? labels.saving : labels.save}
            </Button>
          </footer>
        )}
      </div>
    </Modal>
  );
}

export type { MarkdownComposerLabels } from "./MarkdownComposer";
export type {
  MarkdownComposerAttachmentContext,
  MarkdownComposerAttachmentLabels,
  PendingAttachment,
} from "./attachments";
export { MAX_ATTACHMENT_BYTES } from "./attachments";
