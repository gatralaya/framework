import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";
import { useEffect, useState } from "react";
import { Modal } from "../modal";

type Props = {
  content: string;
  emptyLabel: string;
  compact?: boolean;
  attachmentViewer?: {
    openLabel: string;
    title: string;
    closeLabel: string;
    errorLabel: string;
  };
};

function isTaskAttachmentURL(value: string | undefined) {
  if (!value || typeof window === "undefined") return false;
  try {
    const url = new URL(value, window.location.href);
    return (
      url.origin === window.location.origin &&
      url.pathname.includes("/api/tasks/attachments/")
    );
  } catch {
    return false;
  }
}

function isBrowserImageAttachmentURL(value: string | undefined) {
  if (!isTaskAttachmentURL(value)) return false;
  try {
    const pathname = new URL(value ?? "", window.location.href).pathname;
    return /\.(?:avif|bmp|gif|ico|jpe?g|png|svg|webp)$/i.test(pathname);
  } catch {
    return false;
  }
}

function attachmentName(value: string | undefined) {
  if (!value) return "";
  try {
    return decodeURIComponent(new URL(value, window.location.href).pathname.split("/").pop() ?? "");
  } catch {
    return value;
  }
}

function markdownComponents(
  compact: boolean,
  attachmentViewer?: Props["attachmentViewer"],
  onOpenAttachment?: (src: string, alt: string) => void,
): Components {
  return {
    h1: ({ children }) => (
      <h1
        className={`mb-3 ${compact ? "text-sm" : "text-lg"} font-semibold tracking-tight`}
      >
        {children}
      </h1>
    ),
    h2: ({ children }) => (
      <h2
        className={`mb-2 ${compact ? "text-xs" : "text-base"} font-semibold tracking-tight`}
      >
        {children}
      </h2>
    ),
    h3: ({ children }) => (
      <h3 className={`mb-2 ${compact ? "text-xs" : "text-sm"} font-semibold`}>
        {children}
      </h3>
    ),
    p: ({ children }) => <p className="mb-2 leading-5 last:mb-0">{children}</p>,
    ul: ({ children }) => (
      <ul className="mb-2 list-disc space-y-1 pl-5 last:mb-0">{children}</ul>
    ),
    ol: ({ children }) => (
      <ol className="mb-2 list-decimal space-y-1 pl-5 last:mb-0">{children}</ol>
    ),
    li: ({ children }) => <li className="pl-0.5">{children}</li>,
    blockquote: ({ children }) => (
      <blockquote className="my-2 border-l-2 border-slate-300 pl-3 text-slate-500 dark:border-slate-700 dark:text-slate-400">
        {children}
      </blockquote>
    ),
    a: ({ children, href }) =>
      attachmentViewer && isBrowserImageAttachmentURL(href) ? (
        <a
          href={href}
          onClick={(event) => {
            if (
              event.button !== 0 ||
              event.metaKey ||
              event.ctrlKey ||
              event.shiftKey ||
              event.altKey
            ) {
              return;
            }
            event.preventDefault();
            onOpenAttachment?.(href ?? "", attachmentName(href));
          }}
          className="text-sky-600 underline decoration-sky-500/40 underline-offset-2 hover:text-sky-700 dark:text-sky-400 dark:hover:text-sky-300"
        >
          {children}
        </a>
      ) : (
        <a
          href={href}
          className="text-sky-600 underline decoration-sky-500/40 underline-offset-2 hover:text-sky-700 dark:text-sky-400 dark:hover:text-sky-300"
        >
          {children}
        </a>
      ),
    pre: ({ children }) => (
      <pre
        className={`my-2 overflow-x-auto bg-slate-100 p-3 font-mono ${compact ? "text-[11px]" : "text-xs"} dark:bg-slate-950`}
      >
        {children}
      </pre>
    ),
    code: ({ children, className }) => (
      <code
        className={
          className
            ? `${className} font-mono ${compact ? "text-[11px]" : "text-xs"}`
            : "bg-slate-100 px-1 py-0.5 font-mono text-[0.85em] dark:bg-slate-800"
        }
      >
        {children}
      </code>
    ),
    hr: () => <hr className="my-3 border-slate-200 dark:border-slate-800" />,
    table: ({ children }) => (
      <div className="max-w-full overflow-x-auto rounded">
        <table
          className={`my-2 w-full border-collapse text-left ${compact ? "text-[11px]" : "text-xs"}`}
        >
          {children}
        </table>
      </div>
    ),
    th: ({ children }) => (
      <th className="border border-slate-200 px-2 py-1 font-semibold dark:border-slate-800">
        {children}
      </th>
    ),
    td: ({ children }) => (
      <td className="border border-slate-200 px-2 py-1 dark:border-slate-800">
        {children}
      </td>
    ),
    del: ({ children }) => <del className="text-slate-500">{children}</del>,
    img: ({ src, alt = "" }) =>
      attachmentViewer && isTaskAttachmentURL(src) ? (
        <button
          type="button"
          aria-label={attachmentViewer.openLabel.replace("{name}", alt)}
          onClick={() => onOpenAttachment?.(src ?? "", alt)}
          className="my-2 block max-w-full cursor-zoom-in rounded border border-slate-200 bg-slate-100 p-1 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500 dark:border-slate-700 dark:bg-slate-950"
        >
          <img
            src={src}
            alt={alt}
            className="max-h-[32rem] max-w-full object-contain"
          />
        </button>
      ) : (
        <img src={src} alt={alt} className="my-2 max-w-full" />
      ),
  };
}

export function MarkdownPreview({
  content,
  emptyLabel,
  compact = false,
  attachmentViewer,
}: Props) {
  const [viewer, setViewer] = useState<{ src: string; alt: string } | null>(
    null,
  );
  const [viewerURL, setViewerURL] = useState("");
  const [viewerError, setViewerError] = useState("");

  useEffect(() => {
    if (!viewer) return;
    let active = true;
    let objectURL = "";

    setViewerURL("");
    setViewerError("");
    void fetch(viewer.src, { credentials: "include" })
      .then(async (response) => {
        if (!response.ok || !response.headers.get("content-type")?.startsWith("image/")) {
          throw new Error("not an image");
        }
        const blob = await response.blob();
        objectURL = URL.createObjectURL(blob);
        if (active) setViewerURL(objectURL);
      })
      .catch(() => {
        if (active) setViewerError(attachmentViewer?.errorLabel ?? "");
      });

    return () => {
      active = false;
      if (objectURL) URL.revokeObjectURL(objectURL);
    };
  }, [attachmentViewer?.errorLabel, viewer]);

  if (!content.trim()) {
    return <p className="text-xs text-slate-400 dark:text-slate-500">{emptyLabel}</p>;
  }

  return (
    <>
      <div
        className={`break-words ${compact ? "text-xs" : "text-sm"} text-slate-700 dark:text-slate-200`}
      >
        <ReactMarkdown
          remarkPlugins={[remarkGfm]}
          components={markdownComponents(
            compact,
            attachmentViewer,
            (src, alt) => setViewer({ src, alt }),
          )}
        >
          {content}
        </ReactMarkdown>
      </div>
      {attachmentViewer && viewer && (
        <Modal
          open
          title={attachmentViewer.title}
          closeLabel={attachmentViewer.closeLabel}
          onClose={() => setViewer(null)}
        >
          <div className="flex min-h-64 items-center justify-center p-4">
            {viewerError ? (
              <p role="alert" className="text-sm text-red-600 dark:text-red-400">
                {viewerError}
              </p>
            ) : viewerURL ? (
              <img
                src={viewerURL}
                alt={viewer?.alt ?? ""}
                className="max-h-[calc(100dvh-10rem)] max-w-full object-contain"
              />
            ) : (
              <p role="status" className="text-sm text-slate-500 dark:text-slate-400">
                {attachmentViewer.title}
              </p>
            )}
          </div>
        </Modal>
      )}
    </>
  );
}
