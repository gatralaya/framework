import ReactMarkdown, { type Components } from "react-markdown";
import remarkGfm from "remark-gfm";

type Props = {
  content: string;
  emptyLabel: string;
  compact?: boolean;
};

function markdownComponents(compact: boolean): Components {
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
    a: ({ children, href }) => (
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
      <table
        className={`my-2 w-full border-collapse text-left ${compact ? "text-[11px]" : "text-xs"}`}
      >
        {children}
      </table>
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
  };
}

export function MarkdownPreview({
  content,
  emptyLabel,
  compact = false,
}: Props) {
  if (!content.trim()) {
    return <p className="text-xs text-slate-400 dark:text-slate-500">{emptyLabel}</p>;
  }

  return (
    <div
      className={`break-words ${compact ? "text-xs" : "text-sm"} text-slate-700 dark:text-slate-200`}
    >
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        components={markdownComponents(compact)}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
}
