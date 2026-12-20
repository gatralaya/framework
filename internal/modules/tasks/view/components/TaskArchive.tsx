import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
} from "react";
import { createPortal } from "react-dom";
import {
  IconDotsVertical,
  IconEye,
  IconRestore,
  IconTrash,
} from "@tabler/icons-react";
import { t, getLang } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";
import { Modal } from "../../../../components/modal";
import type { TaskItem } from "../types";
import { TaskLoadingSkeleton } from "./TaskLoadingSkeleton";
import { TaskComments } from "./TaskComments";

type Props = {
  items: TaskItem[];
  loading: boolean;
  busy: boolean;
  username?: string;
  workspaceID?: string;
  currentUserID?: string;
  isWorkspaceOwner?: boolean;
  searchEmpty?: boolean;
  onRestore: (item: TaskItem) => void;
  onDelete: (id: string) => void;
};

function formatTaskDateTime(value: string) {
  return new Intl.DateTimeFormat(getLang(), {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(new Date(value));
}

function ArchiveActionsMenu({
  item,
  busy,
  onDetails,
  onRestore,
  onDelete,
}: {
  item: TaskItem;
  busy: boolean;
  onDetails: () => void;
  onRestore: () => void;
  onDelete: () => void;
}) {
  const [open, setOpen] = useState(false);
  const [menuPosition, setMenuPosition] = useState<{
    top: number;
    right: number;
  } | null>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const menuRef = useRef<HTMLDivElement>(null);

  // Render the menu in a portal so the archive list's overflow/stacking
  // context cannot clip it (most visible on the last archived item).
  const positionMenu = useCallback(() => {
    const rect = containerRef.current?.getBoundingClientRect();
    if (!rect) return;
    // Three compact menu rows fit in ~106px; estimate until measured on mount.
    const menuHeight = menuRef.current?.offsetHeight ?? 106;
    const hasRoomBelow = window.innerHeight - rect.bottom - 8 >= menuHeight;
    setMenuPosition({
      top: hasRoomBelow ? rect.bottom + 4 : Math.max(8, rect.top - menuHeight - 4),
      right: window.innerWidth - rect.right,
    });
  }, []);

  useLayoutEffect(() => {
    if (open) positionMenu();
  }, [open, positionMenu]);

  useEffect(() => {
    if (!open) return;
    const closeOnOutsideClick = (event: PointerEvent) => {
      const target = event.target as Node;
      if (
        !containerRef.current?.contains(target) &&
        !menuRef.current?.contains(target)
      ) {
        setOpen(false);
      }
    };
    const reposition = () => positionMenu();
    document.addEventListener("pointerdown", closeOnOutsideClick);
    window.addEventListener("scroll", reposition, true);
    window.addEventListener("resize", reposition);
    menuRef.current?.querySelector<HTMLButtonElement>('[role="menuitem"]')?.focus();
    return () => {
      document.removeEventListener("pointerdown", closeOnOutsideClick);
      window.removeEventListener("scroll", reposition, true);
      window.removeEventListener("resize", reposition);
    };
  }, [open, positionMenu]);

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (event.key === "Escape") {
      event.preventDefault();
      setOpen(false);
      containerRef.current
        ?.querySelector<HTMLButtonElement>('[aria-haspopup="menu"]')
        ?.focus();
      return;
    }
    if (!["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    const items = Array.from(
      menuRef.current?.querySelectorAll<HTMLButtonElement>(
        '[role="menuitem"]:not(:disabled)',
      ) ?? [],
    );
    if (items.length === 0) return;
    const currentIndex = items.indexOf(document.activeElement as HTMLButtonElement);
    const nextIndex =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? items.length - 1
          : (currentIndex + (event.key === "ArrowDown" ? 1 : -1) + items.length) %
            items.length;
    items[nextIndex]?.focus();
  };

  const runAction = (action: () => void) => {
    setOpen(false);
    action();
  };

  return (
    <div
      ref={containerRef}
      className="relative"
      onKeyDown={open ? handleKeyDown : undefined}
    >
      <Button
        type="button"
        variant="bare"
        aria-label={t("tasks.archive.more_actions", { title: item.title })}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((current) => !current)}
        onKeyDown={(event) => {
          if (event.key === "ArrowDown") {
            event.preventDefault();
            setOpen(true);
          }
        }}
        className="inline-flex h-8 w-8 items-center justify-center p-0 text-slate-500 hover:bg-slate-100 dark:text-slate-400 dark:hover:bg-slate-800"
      >
        <IconDotsVertical aria-hidden="true" className="h-4 w-4" />
      </Button>
      {open &&
        menuPosition &&
        createPortal(
          <div
            ref={menuRef}
            role="menu"
            aria-label={t("tasks.archive.more_actions", { title: item.title })}
            onKeyDown={handleKeyDown}
            className="fixed z-[70] min-w-32 overflow-hidden rounded border border-slate-200 bg-white py-1 shadow-lg dark:border-slate-700 dark:bg-slate-900"
            style={{
              borderRadius: "4px",
              top: menuPosition.top,
              right: menuPosition.right,
            }}
          >
            <button
              type="button"
              role="menuitem"
              onClick={() => runAction(onDetails)}
              aria-label={t("tasks.archive.view_task", { title: item.title })}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-slate-700 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-indigo-500 dark:text-slate-200 dark:hover:bg-slate-800"
            >
              <IconEye aria-hidden="true" className="h-3.5 w-3.5" />
              {t("tasks.archive.details")}
            </button>
            <button
              type="button"
              role="menuitem"
              disabled={busy}
              onClick={() => runAction(onRestore)}
              aria-label={t("tasks.archive.restore_task", { title: item.title })}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-slate-700 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-indigo-500 disabled:cursor-not-allowed disabled:opacity-50 dark:text-slate-200 dark:hover:bg-slate-800"
            >
              <IconRestore aria-hidden="true" className="h-3.5 w-3.5" />
              {t("tasks.archive.restore")}
            </button>
            <button
              type="button"
              role="menuitem"
              disabled={busy}
              onClick={() => runAction(onDelete)}
              aria-label={t("tasks.delete_aria", { title: item.title })}
              className="flex w-full items-center gap-2 px-3 py-2 text-left text-xs text-red-600 hover:bg-red-50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-red-500 disabled:cursor-not-allowed disabled:opacity-50 dark:text-red-400 dark:hover:bg-red-950/40"
            >
              <IconTrash aria-hidden="true" className="h-3.5 w-3.5" />
              {t("tasks.archive.delete")}
            </button>
          </div>,
          document.body,
        )}
    </div>
  );
}

export function TaskArchive({
  items,
  loading,
  busy,
  username = "",
  workspaceID = "",
  currentUserID,
  isWorkspaceOwner = false,
  searchEmpty = false,
  onRestore,
  onDelete,
}: Props) {
  const [selectedTask, setSelectedTask] = useState<TaskItem | null>(null);

  if (loading) {
    return <TaskLoadingSkeleton view="archive" />;
  }

  return items.length === 0 ? (
    <p
      role={searchEmpty ? "status" : undefined}
      className="rounded border border-slate-200 bg-white px-3 py-2.5 text-sm text-slate-500 dark:border-slate-800 dark:bg-slate-950 dark:text-slate-400"
      style={{ borderRadius: "4px" }}
    >
      {searchEmpty ? t("tasks.search.no_results") : t("tasks.archive.empty")}
    </p>
  ) : (
    <div
      className="overflow-hidden rounded border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950"
      style={{ borderRadius: "4px" }}
    >
      {items.map((item, index) => (
        <article
          key={item.id}
          className={`relative grid min-h-20 gap-3 py-3 pl-3 pr-12 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:py-4 sm:pl-4 sm:pr-4 ${
            index < items.length - 1
              ? "border-b border-slate-100 dark:border-slate-800/70"
              : ""
          }`}
        >
          <div className="min-w-0 flex-1">
            <div className="flex min-w-0 flex-wrap items-baseline gap-x-2">
              <h3 className="break-words text-sm font-semibold leading-5 text-slate-800 sm:text-base dark:text-slate-100">
                {item.title}
              </h3>
              {item.archived_at && (
                <time
                  dateTime={item.archived_at}
                  className="shrink-0 text-[11px] leading-4 text-slate-400 dark:text-slate-500"
                >
                  {t("tasks.archive.archived_at", {
                    date: formatTaskDateTime(item.archived_at),
                  })}
                </time>
              )}
            </div>
            {item.details && (
              <p className="mt-1 line-clamp-2 whitespace-pre-wrap text-xs leading-5 text-slate-500 sm:text-sm dark:text-slate-400">
                {item.details}
              </p>
            )}
            {(item.started_at || item.due_date) && (
              <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-[11px] leading-4 text-slate-500 dark:text-slate-400">
                {item.started_at && (
                  <time dateTime={item.started_at}>
                    {t("tasks.started_at", {
                      date: formatTaskDateTime(item.started_at),
                    })}
                  </time>
                )}
                {item.due_date && (
                  <time dateTime={item.due_date}>
                    {t("tasks.due_date", {
                      date: formatTaskDateTime(item.due_date),
                    })}
                  </time>
                )}
              </div>
            )}
          </div>
          <div className="absolute right-3 top-3 flex items-center justify-end sm:static">
            <ArchiveActionsMenu
              item={item}
              busy={busy}
              onDetails={() => setSelectedTask(item)}
              onRestore={() => {
                if (selectedTask?.id === item.id) setSelectedTask(null);
                onRestore(item);
              }}
              onDelete={() => {
                if (selectedTask?.id === item.id) setSelectedTask(null);
                onDelete(item.id);
              }}
            />
          </div>
        </article>
      ))}
      <Modal
        open={selectedTask !== null}
        title={selectedTask?.title ?? ""}
        description={
          selectedTask?.archived_at
            ? t("tasks.archive.archived_at", {
                date: formatTaskDateTime(selectedTask.archived_at),
              })
            : undefined
        }
        closeLabel={t("tasks.details_close", {
          title: selectedTask?.title ?? "",
        })}
        onClose={() => setSelectedTask(null)}
        size="wide"
      >
        {selectedTask && (
          <div className="px-3 py-3 sm:px-4">
            {selectedTask.details && (
              <section
                aria-labelledby={`archived-task-details-${selectedTask.id}`}
                className="mb-4"
              >
                <h3
                  id={`archived-task-details-${selectedTask.id}`}
                  className="mb-1 text-xs font-semibold text-slate-700 dark:text-slate-200"
                >
                  {t("tasks.details_label")}
                </h3>
                <p className="whitespace-pre-wrap break-words text-sm text-slate-700 dark:text-slate-300">
                  {selectedTask.details}
                </p>
              </section>
            )}
            <TaskComments
              taskID={selectedTask.id}
              taskTitle={selectedTask.title}
              username={username}
              workspaceID={workspaceID || selectedTask.workspace_id || ""}
              currentUserID={currentUserID}
              isWorkspaceOwner={isWorkspaceOwner}
              open={selectedTask !== null}
              readOnly
            />
          </div>
        )}
      </Modal>
    </div>
  );
}
