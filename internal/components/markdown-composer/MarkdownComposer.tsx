import { useLayoutEffect, useRef, useState, type KeyboardEvent } from "react";
import {
  IconBlockquote,
  IconBold,
  IconCode,
  IconHeading,
  IconItalic,
  IconLink,
  IconList,
  IconListCheck,
  IconListNumbers,
} from "@tabler/icons-react";
import { TextField } from "../text-field";
import { MarkdownPreview } from "./MarkdownPreview";

export type MarkdownComposerAction =
  | "heading"
  | "bold"
  | "italic"
  | "quote"
  | "code"
  | "link"
  | "unordered-list"
  | "ordered-list"
  | "task-list";

export type MarkdownComposerLabels = {
  contentLabel: string;
  placeholder: string;
  previewEmpty: string;
  write: string;
  preview: string;
  tabsLabel: string;
  toolbarLabel: string;
  formats: Record<MarkdownComposerAction, string>;
  cancel: string;
  save: string;
  saving: string;
  saveErrorFallback: string;
};

type Selection = {
  start: number;
  end: number;
};

type Props = {
  id: string;
  value: string;
  onChange: (value: string) => void;
  labels: MarkdownComposerLabels;
  initialPreview?: boolean;
  disabled?: boolean;
};

const TOOLBAR_GROUPS: MarkdownComposerAction[][] = [
  ["heading", "bold", "italic", "quote", "code", "link"],
  ["unordered-list", "ordered-list", "task-list"],
];

function ToolbarIcon({ action }: { action: MarkdownComposerAction }) {
  const props = { size: 16, stroke: 1.75, "aria-hidden": true };
  switch (action) {
    case "heading":
      return <IconHeading {...props} />;
    case "bold":
      return <IconBold {...props} />;
    case "italic":
      return <IconItalic {...props} />;
    case "quote":
      return <IconBlockquote {...props} />;
    case "code":
      return <IconCode {...props} />;
    case "link":
      return <IconLink {...props} />;
    case "unordered-list":
      return <IconList {...props} />;
    case "ordered-list":
      return <IconListNumbers {...props} />;
    case "task-list":
      return <IconListCheck {...props} />;
  }
}

function toolbarButtonClass() {
  return "inline-flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-sm text-slate-500 transition hover:bg-slate-200 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-400 dark:hover:bg-slate-800 dark:hover:text-slate-100 sm:h-7 sm:w-7";
}

function wrapSelection(
  value: string,
  selection: Selection,
  prefix: string,
  suffix: string,
  placeholder: string,
) {
  const selected = value.slice(selection.start, selection.end) || placeholder;
  const nextValue =
    value.slice(0, selection.start) +
    prefix +
    selected +
    suffix +
    value.slice(selection.end);
  const start = selection.start + prefix.length;
  return {
    value: nextValue,
    selection: { start, end: start + selected.length },
  };
}

function prefixLines(
  value: string,
  selection: Selection,
  prefix: (lineIndex: number) => string,
) {
  const lineStart = value.lastIndexOf("\n", selection.start - 1) + 1;
  const nextNewline = value.indexOf("\n", selection.end);
  const lineEnd = nextNewline === -1 ? value.length : nextNewline;
  const lines = value.slice(lineStart, lineEnd).split("\n");
  const prefixes = lines.map((_, index) => prefix(index));
  const updatedLines = lines.map((line, index) => `${prefixes[index]}${line}`);
  const replacement = updatedLines.join("\n");
  const nextValue = value.slice(0, lineStart) + replacement + value.slice(lineEnd);

  if (selection.start === selection.end) {
    const lineIndex = value.slice(lineStart, selection.start).split("\n").length - 1;
    const prefixBeforeCaret = prefixes
      .slice(0, lineIndex + 1)
      .reduce((length, marker) => length + marker.length, 0);
    const caret = selection.start + prefixBeforeCaret;
    return { value: nextValue, selection: { start: caret, end: caret } };
  }

  const startLineIndex = value.slice(lineStart, selection.start).split("\n").length - 1;
  const endLineIndex = value.slice(lineStart, selection.end).split("\n").length - 1;
  const prefixBeforeStart = prefixes
    .slice(0, startLineIndex + 1)
    .reduce((length, marker) => length + marker.length, 0);
  const prefixBeforeEnd = prefixes
    .slice(0, endLineIndex + 1)
    .reduce((length, marker) => length + marker.length, 0);
  return {
    value: nextValue,
    selection: {
      start: selection.start + prefixBeforeStart,
      end: selection.end + prefixBeforeEnd,
    },
  };
}

export function MarkdownComposer({
  id,
  value,
  onChange,
  labels,
  initialPreview = false,
  disabled = false,
}: Props) {
  const [previewing, setPreviewing] = useState(initialPreview);
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const selectionRef = useRef<Selection>({ start: 0, end: 0 });
  const selectionToRestoreRef = useRef<Selection | null>(null);
  const labelId = `${id}-label`;
  const writeTabId = `${id}-write-tab`;
  const previewTabId = `${id}-preview-tab`;
  const writePanelId = `${id}-write-panel`;
  const previewPanelId = `${id}-preview-panel`;

  useLayoutEffect(() => {
    const selection = selectionToRestoreRef.current;
    if (!selection) return;

    const textarea = textareaRef.current;
    if (!textarea) {
      throw new Error("Markdown composer textarea is not mounted");
    }

    textarea.focus();
    textarea.setSelectionRange(selection.start, selection.end);
    selectionRef.current = selection;
    selectionToRestoreRef.current = null;
  }, [value]);

  const rememberSelection = (textarea: HTMLTextAreaElement) => {
    selectionRef.current = {
      start: textarea.selectionStart,
      end: textarea.selectionEnd,
    };
  };

  const focusTab = (nextPreviewing: boolean) => {
    setPreviewing(nextPreviewing);
    const tabId = nextPreviewing ? previewTabId : writeTabId;
    document.getElementById(tabId)?.focus();
  };

  const handleTabKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    let nextPreviewing: boolean;
    switch (event.key) {
      case "ArrowLeft":
      case "ArrowRight":
        nextPreviewing = !previewing;
        break;
      case "Home":
        nextPreviewing = true;
        break;
      case "End":
        nextPreviewing = false;
        break;
      default:
        return;
    }

    event.preventDefault();
    focusTab(nextPreviewing);
  };

  const handleToolbarKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;

    const toolbar = event.currentTarget.closest('[role="toolbar"]');
    if (!toolbar) return;

    const buttons = Array.from(
      toolbar.querySelectorAll<HTMLButtonElement>("button:not(:disabled)"),
    );
    const currentIndex = buttons.indexOf(event.currentTarget);
    if (currentIndex < 0 || buttons.length === 0) return;

    event.preventDefault();
    const direction = event.key === "ArrowRight" ? 1 : -1;
    const nextIndex = (currentIndex + direction + buttons.length) % buttons.length;
    buttons[nextIndex]?.focus();
  };

  const applyFormatting = (action: MarkdownComposerAction) => {
    const selection = {
      start: Math.min(selectionRef.current.start, value.length),
      end: Math.min(selectionRef.current.end, value.length),
    };
    let result: { value: string; selection: Selection };

    switch (action) {
      case "heading":
        result = prefixLines(value, selection, () => "## ");
        break;
      case "quote":
        result = prefixLines(value, selection, () => "> ");
        break;
      case "unordered-list":
        result = prefixLines(value, selection, () => "- ");
        break;
      case "ordered-list":
        result = prefixLines(value, selection, (index) => `${index + 1}. `);
        break;
      case "task-list":
        result = prefixLines(value, selection, () => "- [ ] ");
        break;
      case "bold":
        result = wrapSelection(value, selection, "**", "**", "text");
        break;
      case "italic":
        result = wrapSelection(value, selection, "*", "*", "text");
        break;
      case "code":
        result = wrapSelection(value, selection, "`", "`", "code");
        break;
      case "link": {
        const label = value.slice(selection.start, selection.end) || "link text";
        const prefix = `[${label}](`;
        const url = "url";
        result = {
          value:
            value.slice(0, selection.start) +
            prefix +
            url +
            ")" +
            value.slice(selection.end),
          selection: {
            start: selection.start + prefix.length,
            end: selection.start + prefix.length + url.length,
          },
        };
        break;
      }
    }

    const textarea = textareaRef.current;
    if (!textarea) {
      throw new Error("Markdown composer textarea is not mounted");
    }
    selectionToRestoreRef.current = result.selection;
    onChange(result.value);
  };

  return (
    <div>
      <label
        id={labelId}
        htmlFor={id}
        className="mb-1 block text-[11px] font-medium text-slate-600 dark:text-slate-300"
      >
        {labels.contentLabel}
      </label>
      <div className="overflow-hidden border border-slate-300 bg-white transition-colors focus-within:border-slate-400 focus-within:ring-1 focus-within:ring-slate-400/20 dark:border-slate-700 dark:bg-slate-950/20 dark:focus-within:border-slate-500 dark:focus-within:ring-slate-400/15">
        <div className="flex min-w-0 flex-col border-b border-slate-300 bg-slate-50 dark:border-slate-700 dark:bg-slate-950/50 sm:flex-row sm:items-center">
          <div
            role="tablist"
            aria-label={labels.tabsLabel}
            className="flex w-full shrink-0 items-center sm:w-auto"
          >
            <button
              type="button"
              role="tab"
              id={previewTabId}
              aria-selected={previewing}
              aria-controls={previewPanelId}
              tabIndex={previewing ? 0 : -1}
              onClick={() => setPreviewing(true)}
              onKeyDown={handleTabKeyDown}
              disabled={disabled}
              className={`flex-1 border-r border-slate-300 px-3 py-2 text-xs transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-sky-500 dark:border-slate-700 sm:flex-none sm:px-2.5 sm:py-1.5 ${
                previewing
                  ? "bg-white font-medium text-slate-900 dark:bg-slate-900 dark:text-slate-100"
                  : "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
              }`}
            >
              {labels.preview}
            </button>
            <button
              type="button"
              role="tab"
              id={writeTabId}
              aria-selected={!previewing}
              aria-controls={writePanelId}
              tabIndex={previewing ? -1 : 0}
              onClick={() => setPreviewing(false)}
              onKeyDown={handleTabKeyDown}
              disabled={disabled}
              className={`flex-1 border-r border-slate-300 px-3 py-2 text-xs transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-sky-500 dark:border-slate-700 sm:flex-none sm:px-2.5 sm:py-1.5 ${
                previewing
                  ? "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
                  : "bg-white font-medium text-slate-900 dark:bg-slate-900 dark:text-slate-100"
              }`}
            >
              {labels.write}
            </button>
          </div>
          {!previewing && (
            <div
              role="toolbar"
              aria-label={labels.toolbarLabel}
              className="flex min-w-0 flex-wrap items-center gap-1 border-t border-slate-300 px-1.5 py-1 dark:border-slate-700 sm:flex-1 sm:flex-nowrap sm:overflow-x-auto sm:border-t-0 sm:py-0"
            >
              {TOOLBAR_GROUPS.map((group, groupIndex) => (
                <div
                  key={group[0]}
                  className="flex shrink-0 items-center gap-0.5"
                >
                  {groupIndex > 0 && (
                    <span
                      aria-hidden="true"
                      className="mx-1 hidden h-5 w-px bg-slate-300 dark:bg-slate-700 sm:block"
                    />
                  )}
                  {group.map((action) => {
                    const label = labels.formats[action];
                    return (
                      <button
                        key={action}
                        type="button"
                        aria-label={label}
                        title={label}
                        disabled={disabled}
                        onMouseDown={(event) => event.preventDefault()}
                        onKeyDown={handleToolbarKeyDown}
                        onClick={() => applyFormatting(action)}
                        className={toolbarButtonClass()}
                      >
                        <ToolbarIcon action={action} />
                      </button>
                    );
                  })}
                </div>
              ))}
            </div>
          )}
        </div>
        <div
          role="tabpanel"
          id={writePanelId}
          aria-labelledby={writeTabId}
          hidden={previewing}
          className="p-1.5"
        >
          <TextField
            as="textarea"
            id={id}
            label={labels.contentLabel}
            hideLabel
            aria-labelledby={labelId}
            value={value}
            onChange={(event) => {
              rememberSelection(event.currentTarget);
              onChange(event.currentTarget.value);
            }}
            onSelect={(event) => rememberSelection(event.currentTarget)}
            onBlur={(event) => rememberSelection(event.currentTarget)}
            placeholder={labels.placeholder}
            rows={6}
            disabled={disabled}
            textareaRef={textareaRef}
            controlClassName="markdown-composer-control min-h-36 max-h-[40dvh] resize-y rounded-none border-0 bg-transparent px-2.5 py-2.5 text-sm leading-5 shadow-none focus:border-transparent focus:ring-0 focus-visible:ring-0 focus-visible:ring-offset-0 dark:bg-transparent sm:min-h-48 sm:max-h-[45vh]"
          />
        </div>
        <div
          role="tabpanel"
          id={previewPanelId}
          aria-labelledby={previewTabId}
          hidden={!previewing}
          className="min-h-48 overflow-auto bg-transparent p-2.5"
        >
          <MarkdownPreview content={value} emptyLabel={labels.previewEmpty} />
        </div>
      </div>
    </div>
  );
}
