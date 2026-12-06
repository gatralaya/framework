import { useEffect, useState, type KeyboardEvent } from "react";
import {
  listTasks,
  listArchivedTasks,
  getArchiveSettings,
  updateArchiveSettings,
  createTask,
  updateTask,
  archiveTask as archiveTaskAPI,
  restoreTask as restoreTaskAPI,
  deleteTask,
} from "./api";
import { t } from "../../../modules/index/view/i18n";
import {
  PageTitle,
  SiteShell,
} from "../../../modules/index/view/shell";
import { UserMenu, useCurrentUser } from "../../../components/user-menu";
import { TaskHeader } from "./components/TaskHeader";
import { TaskList } from "./components/TaskList";
import { TaskBoard } from "./components/TaskBoard";
import { TaskArchive } from "./components/TaskArchive";
import { TaskLoadingSkeleton } from "./components/TaskLoadingSkeleton";
import {
  TASK_STATUSES,
  DEFAULT_ARCHIVE_AFTER_DAYS,
  type ArchiveSettings,
  type TaskItem,
  type TaskStatus,
} from "./types";

type Props = {
  /** Sembunyikan judul internal bila induk sudah menyediakan judul. */
  showHeader?: boolean;
  view?: TaskView;
  onViewChange?: (view: TaskView) => void;
};

const TASK_VIEWS = ["board", "list", "archive"] as const;
export type TaskView = (typeof TASK_VIEWS)[number];

type TaskRoute = { view: TaskView; path: string };

function isTaskView(value: string | null): value is TaskView {
  return TASK_VIEWS.some((view) => view === value);
}

function readTaskRoute(): TaskRoute {
  const url = new URL(window.location.href);
  const requestedView = url.searchParams.get("view");
  const view = isTaskView(requestedView) ? requestedView : "board";
  return {
    view,
    path:
      url.pathname === "/tasks"
        ? canonicalTaskPath(view, url.hash)
        : `${url.pathname}${url.search}${url.hash}`,
  };
}

function canonicalTaskPath(view: TaskView, hash = "") {
  return `/tasks?view=${view}${hash}`;
}

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function replaceMovedTask(
  current: TaskItem[],
  previous: TaskItem,
  updated: TaskItem,
) {
  const groups = new Map<TaskStatus, TaskItem[]>(
    TASK_STATUSES.map((status) => [
      status,
      current
        .filter((item) => item.status === status && item.id !== updated.id)
        .sort((a, b) => a.position - b.position),
    ]),
  );
  const destination = groups.get(updated.status);
  if (!destination) return current;
  destination.splice(
    Math.max(0, Math.min(updated.position, destination.length)),
    0,
    updated,
  );
  const result = current.filter(
    (item) =>
      item.id !== updated.id &&
      item.status !== previous.status &&
      item.status !== updated.status,
  );
  for (const status of TASK_STATUSES) {
    if (status !== previous.status && status !== updated.status) continue;
    const group = groups.get(status) ?? [];
    result.push(...group.map((item, index) => ({ ...item, position: index })));
  }
  return result;
}

function removeFromActiveTasks(current: TaskItem[], id: string) {
  const removed = current.find((item) => item.id === id);
  const remaining = current.filter((item) => item.id !== id);
  if (!removed) return remaining;
  const group = remaining
    .filter((item) => item.status === removed.status)
    .sort((a, b) => a.position - b.position);
  const positions = new Map(group.map((item, index) => [item.id, index]));
  return remaining.map((item) => {
    if (item.status !== removed.status) return item;
    return { ...item, position: positions.get(item.id) ?? item.position };
  });
}

function sortTasks(items: TaskItem[]) {
  return items.sort(
    (a, b) =>
      TASK_STATUSES.indexOf(a.status) - TASK_STATUSES.indexOf(b.status) ||
      a.position - b.position,
  );
}

function sortArchivedTasks(items: TaskItem[]) {
  return items.sort((a, b) =>
    (b.archived_at ?? "").localeCompare(a.archived_at ?? ""),
  );
}

export function TasksPage({
  showHeader = true,
  view = "board",
  onViewChange = () => {},
}: Props = {}) {
  const [items, setItems] = useState<TaskItem[]>([]);
  const [archivedItems, setArchivedItems] = useState<TaskItem[]>([]);
  const [archiveSettings, setArchiveSettings] = useState<ArchiveSettings>({
    archive_after_days: DEFAULT_ARCHIVE_AFTER_DAYS,
  });
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [loadingTasks, setLoadingTasks] = useState(true);
  const [loadingArchive, setLoadingArchive] = useState(false);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const data = await listTasks();
        if (!cancelled) setItems(data.tasks);
      } catch (err: unknown) {
        if (!cancelled) setError(errorMessage(err, t("tasks.error_load")));
      } finally {
        if (!cancelled) setLoadingTasks(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    if (view !== "archive") return;
    let cancelled = false;
    setLoadingArchive(true);
    setError("");
    Promise.all([listArchivedTasks(), getArchiveSettings()])
      .then(([archiveData, settingsData]) => {
        if (cancelled) return;
        setArchivedItems(archiveData.tasks);
        setArchiveSettings(settingsData.settings);
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          setError(errorMessage(err, t("tasks.archive.error_load")));
        }
      })
      .finally(() => {
        if (!cancelled) setLoadingArchive(false);
      });
    return () => {
      cancelled = true;
    };
  }, [view]);

  const add = async (title: string, status: TaskStatus, details: string) => {
    setError("");
    setBusy(true);
    try {
      const data = await createTask(title, status, details);
      setItems((current) => sortTasks([...current, data.task]));
      return true;
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_create")));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const moveTask = async (
    item: TaskItem,
    status: TaskStatus,
    position?: number,
  ) => {
    if (item.status === status && position === undefined) return;
    setError("");
    setBusy(true);
    const destinationPosition =
      position ??
      (status === item.status
        ? item.position
        : items.filter((task) => task.status === status).length);
    const optimisticTask = {
      ...item,
      status,
      position: destinationPosition,
    };
    setItems((current) => replaceMovedTask(current, item, optimisticTask));
    try {
      const data = await updateTask(item.id, {
        status,
        ...(position === undefined ? {} : { position }),
      });
      setItems((current) => replaceMovedTask(current, optimisticTask, data.task));
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_update")));
      setItems((current) => {
        const moved = current.find((task) => task.id === item.id);
        if (!moved) return current;
        return replaceMovedTask(current, moved, {
          ...moved,
          status: item.status,
          position: item.position,
        });
      });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (id: string) => {
    setError("");
    setBusy(true);
    try {
      await deleteTask(id);
      setItems((current) => removeFromActiveTasks(current, id));
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_delete")));
    } finally {
      setBusy(false);
    }
  };

  const archive = async (id: string) => {
    setError("");
    setBusy(true);
    try {
      const data = await archiveTaskAPI(id);
      setItems((current) => removeFromActiveTasks(current, id));
      setArchivedItems((current) =>
        sortArchivedTasks([
          data.task,
          ...current.filter((task) => task.id !== id),
        ]),
      );
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.archive.error_archive")));
    } finally {
      setBusy(false);
    }
  };

  const restore = async (item: TaskItem) => {
    setError("");
    setBusy(true);
    try {
      const data = await restoreTaskAPI(item.id);
      setArchivedItems((current) =>
        current.filter((task) => task.id !== item.id),
      );
      setItems((current) =>
        sortTasks([
          ...current.filter((task) => task.id !== item.id),
          data.task,
        ]),
      );
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.archive.error_restore")));
    } finally {
      setBusy(false);
    }
  };

  const deleteArchived = async (id: string) => {
    setError("");
    setBusy(true);
    try {
      await deleteTask(id);
      setArchivedItems((current) =>
        current.filter((task) => task.id !== id),
      );
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_delete")));
    } finally {
      setBusy(false);
    }
  };

  const saveArchiveSettings = async (days: number) => {
    setError("");
    setBusy(true);
    try {
      const data = await updateArchiveSettings(days);
      setArchiveSettings(data.settings);
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.archive.error_settings")));
    } finally {
      setBusy(false);
    }
  };

  const saveTask = async (
    item: TaskItem,
    updates: { title: string; details: string },
  ) => {
    setError("");
    try {
      const data = await updateTask(item.id, updates);
      setItems((current) =>
        current.map((task) => (task.id === item.id ? data.task : task)),
      );
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_update")));
      throw err;
    }
  };

  const handleTabKeyDown = (
    event: KeyboardEvent<HTMLButtonElement>,
    current: TaskView,
  ) => {
    if (!["ArrowLeft", "ArrowRight", "Home", "End"].includes(event.key)) return;
    event.preventDefault();
    const currentIndex = TASK_VIEWS.indexOf(current);
    const nextIndex =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? TASK_VIEWS.length - 1
          : (currentIndex +
              (event.key === "ArrowRight" ? 1 : -1) +
              TASK_VIEWS.length) %
            TASK_VIEWS.length;
    const next = TASK_VIEWS[nextIndex];
    if (!next) return;
    onViewChange(next);
    document.getElementById(`tasks-tab-${next}`)?.focus();
  };

  return (
    <div className="w-full" aria-busy={loadingTasks || loadingArchive || busy}>
      {showHeader && <TaskHeader />}
      <div
        role="tablist"
        aria-label={t("tasks.views")}
        className="mb-4 inline-flex gap-1 border border-slate-200 bg-slate-100 p-1 dark:border-slate-800 dark:bg-slate-900"
      >
        {TASK_VIEWS.map((tab) => (
          <button
            key={tab}
            id={`tasks-tab-${tab}`}
            type="button"
            role="tab"
            aria-selected={view === tab}
            aria-controls="tasks-view-panel"
            tabIndex={view === tab ? 0 : -1}
            onClick={() => onViewChange(tab)}
            onKeyDown={(event) => handleTabKeyDown(event, tab)}
            className={`px-3 py-1.5 text-xs font-medium focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
              view === tab
                ? "bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white"
                : "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
            }`}
          >
            {t(`tasks.view.${tab}`)}
          </button>
        ))}
      </div>
      {error && (
        <p
          role="alert"
          className="mb-4 border-l-2 border-red-500 px-3 py-2 text-sm text-red-600 dark:text-red-400"
        >
          {error}
        </p>
      )}
      <div
        id="tasks-view-panel"
        role="tabpanel"
        aria-labelledby={`tasks-tab-${view}`}
        tabIndex={0}
      >
        {loadingTasks ? (
          <TaskLoadingSkeleton view={view} />
        ) : view === "board" ? (
          <TaskBoard
            items={items}
            busy={busy}
            onAddTask={add}
            onStatusChange={(item, status) => void moveTask(item, status)}
            onMove={(item, position) =>
              void moveTask(item, item.status, position)
            }
            onDropTask={(sourceID, status, position) => {
              const source = items.find((item) => item.id === sourceID);
              if (source) void moveTask(source, status, position);
            }}
            onRemove={(id) => void remove(id)}
            onArchive={(id) => void archive(id)}
            onUpdateTask={saveTask}
          />
        ) : view === "list" ? (
          <TaskList
            items={items}
            busy={busy}
            onAddTask={add}
            onStatusChange={(item, status) => void moveTask(item, status)}
            onMove={(item, position) =>
              void moveTask(item, item.status, position)
            }
            onRemove={(id) => void remove(id)}
            onArchive={(id) => void archive(id)}
            onUpdateTask={saveTask}
          />
        ) : (
          <TaskArchive
            items={archivedItems}
            settings={archiveSettings}
            loading={loadingArchive}
            busy={busy}
            onSaveSettings={saveArchiveSettings}
            onRestore={(item) => void restore(item)}
            onDelete={(id) => void deleteArchived(id)}
          />
        )}
      </div>
    </div>
  );
}

export function TasksApp() {
  const [route, setRoute] = useState<TaskRoute>(readTaskRoute);
  const [user, , userLoading] = useCurrentUser();

  useEffect(() => {
    const normalize = () => {
      const current = readTaskRoute();
      const canonical = canonicalTaskPath(current.view, window.location.hash);
      if (
        window.location.pathname === "/tasks" &&
        `${window.location.pathname}${window.location.search}${window.location.hash}` !==
          canonical
      ) {
        window.history.replaceState(null, "", canonical);
        current.path = canonical;
      }
      setRoute(current);
    };
    normalize();
    window.addEventListener("popstate", normalize);
    return () => window.removeEventListener("popstate", normalize);
  }, []);

  const navigate = (href: string) => {
    const target = new URL(href, window.location.href);
    if (target.pathname !== "/tasks") {
      window.location.assign(target.href);
      return;
    }
    const requestedView = target.searchParams.get("view");
    const view = isTaskView(requestedView) ? requestedView : "board";
    const path = canonicalTaskPath(view, target.hash);
    if (`${window.location.pathname}${window.location.search}${window.location.hash}` !== path) {
      window.history.pushState(null, "", path);
    }
    setRoute({ view, path });
  };

  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.tasks")}</PageTitle>}
      navPath={route.path}
      onNavigate={navigate}
      contentClassName="max-w-7xl"
      mainClassName="tasks-scroll px-4 py-4 sm:px-6 sm:py-6 xl:px-8 xl:py-8"
      headerTrailing={<UserMenu user={user} loading={userLoading} />}
    >
      <TasksPage
        showHeader={false}
        view={route.view}
        onViewChange={(view) => navigate(canonicalTaskPath(view))}
      />
    </SiteShell>
  );
}
