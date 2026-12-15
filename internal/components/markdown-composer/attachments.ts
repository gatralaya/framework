export const MAX_ATTACHMENT_BYTES = 10 * 1024 * 1024;

export type AttachmentSource = "drop" | "picker" | "paste";

export type PendingAttachment = {
  id: string;
  file: File;
  target: string;
  previewURL?: string;
};

export type MarkdownComposerAttachmentLabels = {
  label: string;
  choose: string;
  drop: string;
  pendingStatus: string;
  pendingStatusOne: string;
  pendingList: string;
  remove: string;
  previewAlt: string;
  unknownType: string;
  metadata: string;
  tooLarge: string;
};

export type MarkdownComposerAttachmentContext = {
  ownerNamespace: string;
  workspaceID: string;
};

export type AttachmentSelection = {
  start: number;
  end: number;
};

function createAttachmentID() {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`;
}

function escapeMarkdownLabel(value: string) {
  return value.replace(/([\\[\]])/g, "\\$1");
}

function escapeRegExp(value: string) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function encodePathSegment(value: string) {
  return encodeURIComponent(value).replace(
    /[!'()*]/g,
    (character) => `%${character.charCodeAt(0).toString(16).toUpperCase()}`,
  );
}

export function attachmentTarget(
  context: MarkdownComposerAttachmentContext,
  attachmentID: string,
  fileName: string,
) {
  return `/${encodePathSegment(context.ownerNamespace)}/api/tasks/attachments/${encodePathSegment(context.workspaceID)}/${encodePathSegment(attachmentID)}/${encodePathSegment(fileName)}`;
}

export function createPendingAttachment(
  file: File,
  context: MarkdownComposerAttachmentContext,
): PendingAttachment {
  const id = createAttachmentID();
  const previewURL =
    typeof URL.createObjectURL === "function"
      ? URL.createObjectURL(file)
      : undefined;
  return {
    id,
    file,
    target: attachmentTarget(context, id, file.name),
    previewURL,
  };
}

export function attachmentPreviewKind(file: File) {
  if (file.type.startsWith("image/")) return "image";
  if (file.type.startsWith("video/")) return "video";
  if (file.type.startsWith("audio/")) return "audio";
  if (file.type === "application/pdf") return "pdf";
  return "metadata";
}

export function formatAttachmentSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function attachmentMarkdown(
  attachment: PendingAttachment,
  source: AttachmentSource,
) {
  const label = escapeMarkdownLabel(attachment.file.name);
  const prefix =
    source === "paste" && attachmentPreviewKind(attachment.file) === "image"
      ? "!"
      : "";
  return `${prefix}[${label}](${attachment.target})`;
}

export function insertAttachmentMarkdown(
  value: string,
  selection: AttachmentSelection,
  attachments: PendingAttachment[],
  source: AttachmentSource,
) {
  const markdown = attachments
    .map((attachment) => attachmentMarkdown(attachment, source))
    .join("\n");
  const before = value.slice(0, selection.start);
  const after = value.slice(selection.end);
  const prefix = before && !before.endsWith("\n") ? "\n" : "";
  const suffix = after && !after.startsWith("\n") ? "\n" : "";
  const inserted = `${prefix}${markdown}${suffix}`;
  const caret = selection.start + inserted.length - suffix.length;
  return {
    value: before + inserted + after,
    selection: { start: caret, end: caret },
  };
}

export function removeAttachmentMarkdown(value: string, target: string) {
  const pattern = new RegExp(
    `!?\\[(?:\\\\.|[^\\]\\r\\n])*\\]\\(${escapeRegExp(target)}\\)`,
    "g",
  );
  return value.replace(pattern, "");
}

export function removeAttachmentsMarkdown(
  value: string,
  attachments: PendingAttachment[],
) {
  return attachments.reduce(
    (current, attachment) =>
      removeAttachmentMarkdown(current, attachment.target),
    value,
  );
}
