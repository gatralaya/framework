import { useCallback, useEffect, useState, type KeyboardEvent } from "react";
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
  createTaskGroup,
  updateTaskGroup,
  deleteTaskGroup,
  listWorkspaces,
  listWorkspaceMembers,
} from "./api";
import { t } from "../../../modules/index/view/i18n";
import {
  PageTitle,
  SiteShell,
} from "../../../modules/index/view/shell";
import { UserMenu, useCurrentUser } from "../../../components/user-menu";
import { Button } from "../../../components/button";
import { TaskHeader } from "./components/TaskHeader";
import { TaskList } from "./components/TaskList";
import { TaskBoard } from "./components/TaskBoard";
import { TaskArchive } from "./components/TaskArchive";
import { TaskManual } from "./components/TaskManual";
import { ArchiveRetentionForm } from "./components/ArchiveRetentionForm";
import { TaskLoadingSkeleton } from "./components/TaskLoadingSkeleton";
import { WorkspacePills } from "../../workspaces/view/components/WorkspacePills";
import {
  DEFAULT_ARCHIVE_AFTER_DAYS,
  TASK_STATUSES,
  type ArchiveSettings,
  type TaskGroup,
  type TaskItem,
  type TaskStatus,
  type Workspace,
  type WorkspaceMember,
} from "./types";

type Props = {
  /** Sembunyikan judul internal bila induk sudah menyediakan judul. */
  showHeader?: boolean;
  /** Username (email) untuk prefix URL API. */
  username?: string;
  view?: TaskView;
  onViewChange?: (view: TaskView) => void;
  workspaceID?: string;
  onWorkspaceChange?: (workspaceID: string) => void;
  onWorkspaceContextChange?: (context: {
    workspaces: Workspace[];
    active?: Workspace;
  }) => void;
  currentUserID?: string;
};

const TASK_VIEWS = ["board", "list", "archive"] as const;
export type TaskView = (typeof TASK_VIEWS)[number];

const LAST_WORKSPACE_KEY = "tasks.workspace";

function readLastWorkspace() {
  try {
    return window.localStorage.getItem(LAST_WORKSPACE_KEY) ?? "";
  } catch {
    return "";
  }
}

function rememberWorkspace(workspaceID: string) {
  try {
    window.localStorage.setItem(LAST_WORKSPACE_KEY, workspaceID);
  } catch {
    // Penyimpanan lokal tidak wajib tersedia.
  }
}

type TaskRoute = { view: TaskView; workspace: string; path: string };

function isTaskView(value: string | null): value is TaskView {
  return TASK_VIEWS.some((view) => view === value);
}

function readTaskRoute(username: string): TaskRoute {
  const url = new URL(window.location.href);
  const requestedView = url.searchParams.get("view");
  const view = isTaskView(requestedView) ? requestedView : "board";
  const workspace = url.searchParams.get("workspace") ?? "";
  const basePath = `/${encodeURIComponent(username)}/tasks`;
  return {
    view,
    workspace,
    path:
      url.pathname === basePath
        ? canonicalTaskPath(username, view, workspace, url.hash)
        : `${url.pathname}${url.search}${url.hash}`,
  };
}

function canonicalTaskPath(
  username: string,
  view: TaskView,
  workspace = "",
  hash = "",
) {
  const params = new URLSearchParams();
  if (workspace) params.set("workspace", workspace);
  params.set("view", view);
  return `/${username}/tasks?${params.toString()}${hash}`;
}

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function replaceMovedTask(
  current: TaskItem[],
  previous: TaskItem,
  updated: TaskItem,
  groups: TaskGroup[],
) {
  const statusIDs = groups.map((group) => group.id);
  const groupsByStatus = new Map<TaskStatus, TaskItem[]>(
    statusIDs.map((status) => [
      status,
      current
        .filter((item) => item.status === status && item.id !== updated.id)
        .sort((a, b) => a.position - b.position),
    ]),
  );
  const destination = groupsByStatus.get(updated.status);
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
  for (const status of statusIDs) {
    if (status !== previous.status && status !== updated.status) continue;
    const statusItems = groupsByStatus.get(status) ?? [];
    result.push(...statusItems.map((item, index) => ({ ...item, position: index })));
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

function sortTasks(items: TaskItem[], groups: TaskGroup[]) {
  const statusIDs = groups.map((group) => group.id);
  return items.sort(
    (a, b) =>
      statusIDs.indexOf(a.status) - statusIDs.indexOf(b.status) ||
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
  username = "",
  view = "board",
  onViewChange = () => {},
  workspaceID,
  onWorkspaceChange = () => {},
  onWorkspaceContextChange,
  currentUserID,
}: Props = {}) {
  const [items, setItems] = useState<TaskItem[]>([]);
  const [groups, setGroups] = useState<TaskGroup[]>([]);
  const [archivedItems, setArchivedItems] = useState<TaskItem[]>([]);
  const [archiveSettings, setArchiveSettings] = useState<ArchiveSettings>({
    archive_after_days: DEFAULT_ARCHIVE_AFTER_DAYS,
  });
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [activeWorkspaceID, setActiveWorkspaceID] = useState(workspaceID ?? "");
  const [members, setMembers] = useState<WorkspaceMember[]>([]);
  const [workspaceError, setWorkspaceError] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [loadingTasks, setLoadingTasks] = useState(true);
  const [workspaceReady, setWorkspaceReady] = useState(false);
  const [loadingArchive, setLoadingArchive] = useState(false);
  const [addingGroup, setAddingGroup] = useState(false);
  const [groupName, setGroupName] = useState("");

  const activeWorkspace = workspaces.find(
    (workspace) => workspace.id === activeWorkspaceID,
  );

  useEffect(() => {
    if (!workspaceReady) return;
    onWorkspaceContextChange?.({ workspaces, active: activeWorkspace });
  }, [workspaces, activeWorkspace, onWorkspaceContextChange]);

  useEffect(() => {
    setActiveWorkspaceID(workspaceID ?? "");
  }, [workspaceID]);

  useEffect(() => {
    if (!username) return;
    let cancelled = false;
    listWorkspaces(username)
      .then((data) => {
        if (cancelled) return;
        const list = data.workspaces ?? [];
        setWorkspaces(list);
        setWorkspaceError("");
        const requested = workspaceID ?? "";
        if (!requested && list.length > 0) {
          const remembered = readLastWorkspace();
          const preferred =
            list.find((workspace) => workspace.id === remembered) ??
            list.find((workspace) => workspace.type === "personal") ??
            list[0];
          if (preferred) {
            rememberWorkspace(preferred.id);
            setActiveWorkspaceID(preferred.id);
            onWorkspaceChange(preferred.id);
          }
          setWorkspaceReady(true);
          return;
        }
        if (requested && list.some((workspace) => workspace.id === requested)) {
          rememberWorkspace(requested);
          setWorkspaceReady(true);
          return;
        }
        if (requested) {
          setWorkspaceError(t("tasks.workspace.access_denied"));
          const fallback = list.find((workspace) => workspace.type === "personal") ?? list[0];
          if (fallback) {
            rememberWorkspace(fallback.id);
            setActiveWorkspaceID(fallback.id);
            onWorkspaceChange(fallback.id);
          }
          setWorkspaceReady(true);
          return;
        }
        setWorkspaceReady(true);
      })
      .catch(() => {
        if (!cancelled) {
          setWorkspaceError(t("tasks.workspace.error_load"));
          setWorkspaceReady(true);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [username, workspaceID]);

  useEffect(() => {
    if (!username || !workspaceReady) return;
    if (!activeWorkspaceID) {
      setMembers([]);
      return;
    }
    let cancelled = false;
    listWorkspaceMembers(username, activeWorkspaceID)
      .then((data) => {
        if (!cancelled) setMembers(data.members ?? []);
      })
      .catch(() => {
        if (!cancelled) setMembers([]);
      });
    return () => {
      cancelled = true;
    };
  }, [username, activeWorkspaceID, workspaceReady]);

  useEffect(() => {
    if (!workspaceReady) return;
    if (!activeWorkspaceID) {
      setLoadingTasks(false);
      return;
    }
    let cancelled = false;
    setLoadingTasks(true);
    setError("");
    (async () => {
      try {
        const data = await listTasks(username, activeWorkspaceID || undefined);
        if (cancelled) return;
        setItems(data.tasks);
        if (data.workspace) {
          setWorkspaces((current) => {
            if (current.some((workspace) => workspace.id === data.workspace?.id)) {
              return current;
            }
            return [...current, data.workspace as Workspace];
          });
        }
        setGroups(
          data.groups && data.groups.length > 0
            ? data.groups
            : TASK_STATUSES.map((id, position) => ({
                id,
                name: id,
                position,
                is_done: id === "done",
                is_default: true,
                created_at: "",
                updated_at: "",
              })),
        );
      } catch (err: unknown) {
        if (!cancelled) setError(errorMessage(err, t("tasks.error_load")));
      } finally {
        if (!cancelled) setLoadingTasks(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [username, activeWorkspaceID, workspaceReady]);

  useEffect(() => {
    if (view !== "archive" || !workspaceReady) return;
    if (!activeWorkspaceID) {
      setLoadingArchive(false);
      return;
    }
    let cancelled = false;
    setLoadingArchive(true);
    setError("");
    (async () => {
      try {
        const archiveData = await listArchivedTasks(username, activeWorkspaceID || undefined);
        if (cancelled) return;
        setArchivedItems(archiveData.tasks ?? []);
      } catch (err: unknown) {
        if (!cancelled) {
          setArchivedItems([]);
          setError(errorMessage(err, t("tasks.archive.error_load")));
        }
      }

      try {
        const settingsData = await getArchiveSettings(username, activeWorkspaceID || undefined);
        if (!cancelled && settingsData?.settings) {
          setArchiveSettings(settingsData.settings);
        }
      } catch {
        // Pengaturan arsip opsional; kegagalan memuatnya tidak memblokir daftar arsip.
      } finally {
        if (!cancelled) setLoadingArchive(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [view, activeWorkspaceID, workspaceReady]);

  const addGroup = async (name: string) => {
    setError("");
    setBusy(true);
    try {
      const data = await createTaskGroup(username, name, activeWorkspaceID || undefined);
      setGroups((current) => [...current, data.group].sort((a, b) => a.position - b.position));
      return true;
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.groups.error_create")));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const renameGroup = async (id: string, name: string) => {
    setError("");
    setBusy(true);
    try {
      const data = await updateTaskGroup(username, id, { name }, activeWorkspaceID || undefined);
      setGroups((current) =>
        current.map((group) => (group.id === id ? data.group : group)),
      );
      return true;
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.groups.error_update")));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const moveGroup = async (id: string, position: number) => {
    setError("");
    setBusy(true);
    try {
      const data = await updateTaskGroup(username, id, { position }, activeWorkspaceID || undefined);
      setGroups((current) => {
        const ordered = [...current].sort((a, b) => a.position - b.position);
        const movedGroup = ordered.find((group) => group.id === id);
        if (!movedGroup) return current;

        const remaining = ordered.filter((group) => group.id !== id);
        const targetPosition = Math.max(
          0,
          Math.min(data.group.position, remaining.length),
        );
        remaining.splice(targetPosition, 0, { ...movedGroup, ...data.group });
        return remaining.map((group, index) => ({ ...group, position: index }));
      });
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.groups.error_update")));
    } finally {
      setBusy(false);
    }
  };

  const removeGroup = async (id: string) => {
    setError("");
    setBusy(true);
    try {
      await deleteTaskGroup(username, id, activeWorkspaceID || undefined);
      setGroups((current) =>
        current
          .filter((group) => group.id !== id)
          .map((group, index) => ({ ...group, position: index })),
      );
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.groups.error_delete")));
    } finally {
      setBusy(false);
    }
  };

  const add = async (
    title: string,
    status: TaskStatus,
    details: string,
    startedAt: string | null,
    dueDate: string | null,
  ) => {
    setError("");
    setBusy(true);
    try {
      const data = await createTask(
        username,
        title,
        status,
        details,
        activeWorkspaceID || undefined,
        undefined,
        startedAt,
        dueDate,
      );
      setItems((current) => sortTasks([...current, data.task], groups));
      return true;
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_create")));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const addSubtask = async (
    parent: TaskItem,
    title: string,
    assigneeID: string | null,
  ) => {
    setError("");
    setBusy(true);
    try {
      // Status awal dan relasi ditentukan server; argumen status tidak dikirim.
      const data = await createTask(
        username,
        title,
        "todo",
        "",
        activeWorkspaceID || undefined,
        assigneeID,
        undefined,
        undefined,
        parent.id,
      );
      setItems((current) => sortTasks([...current, data.task], groups));
      return true;
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.subtasks.error_add")));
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
    setItems((current) => replaceMovedTask(current, item, optimisticTask, groups));
    try {
      const data = await updateTask(username, item.id, {
        status,
        ...(position === undefined ? {} : { position }),
        workspace_id: activeWorkspaceID || undefined,
      });
      setItems((current) => replaceMovedTask(current, optimisticTask, data.task, groups));
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.error_update")));
      setItems((current) => {
        const moved = current.find((task) => task.id === item.id);
        if (!moved) return current;
        return replaceMovedTask(current, moved, {
          ...moved,
          status: item.status,
          position: item.position,
        }, groups);
      });
    } finally {
      setBusy(false);
    }
  };

  const remove = async (id: string) => {
    setError("");
    setBusy(true);
    try {
      await deleteTask(username, id, activeWorkspaceID || undefined);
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
      const data = await archiveTaskAPI(username, id, activeWorkspaceID || undefined);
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
      const data = await restoreTaskAPI(username, item.id, activeWorkspaceID || undefined);
      setArchivedItems((current) =>
        current.filter((task) => task.id !== item.id),
      );
      setItems((current) =>
        sortTasks([
          ...current.filter((task) => task.id !== item.id),
          data.task,
        ], groups),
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
      await deleteTask(username, id, activeWorkspaceID || undefined);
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
      const data = await updateArchiveSettings(username, days, activeWorkspaceID || undefined);
      setArchiveSettings(data.settings);
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.archive.error_settings")));
    } finally {
      setBusy(false);
    }
  };

  const assign = async (item: TaskItem, assigneeID: string | null) => {
    setError("");
    try {
      const data = await updateTask(username, item.id, {
        assignee_id: assigneeID,
        workspace_id: activeWorkspaceID || undefined,
      });
      setItems((current) =>
        current.map((task) => (task.id === item.id ? data.task : task)),
      );
    } catch (err: unknown) {
      setError(errorMessage(err, t("tasks.assignment.assign_failed")));
      throw err;
    }
  };

  const saveTask = async (
    item: TaskItem,
    updates: {
      title: string;
      details: string;
      started_at: string | null;
      due_date: string | null;
    },
  ) => {
    setError("");
    try {
      const data = await updateTask(username, item.id, {
        ...updates,
        workspace_id: activeWorkspaceID || undefined,
      });
      setItems((current) =>
        current.map((task) => {
          if (task.id === item.id) return data.task;
          if (task.parent_task_id === item.id) {
            return {
              ...task,
              parent: { id: data.task.id, title: data.task.title },
            };
          }
          return task;
        }),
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
      {workspaceError && (
        <p
          role="alert"
          className="mb-4 border-l-2 border-amber-500 px-3 py-2 text-sm text-amber-700 dark:text-amber-400"
        >
          {workspaceError}
        </p>
      )}
      <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
        <div
          role="tablist"
          aria-label={t("tasks.views")}
          className="inline-flex gap-1 border border-slate-200 bg-slate-100 p-1 dark:border-slate-800 dark:bg-slate-900"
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
        {view === "archive" ? (
          !loadingArchive && (
            <ArchiveRetentionForm
              settings={archiveSettings}
              busy={busy}
              onSaveSettings={saveArchiveSettings}
            />
          )
        ) : addingGroup ? (
            <form
              className="flex items-center gap-1"
              onSubmit={async (event) => {
                event.preventDefault();
                const ok = await addGroup(groupName);
                if (ok) {
                  setAddingGroup(false);
                  setGroupName("");
                }
              }}
            >
              <input
                autoFocus
                value={groupName}
                onChange={(event) => setGroupName(event.target.value)}
                maxLength={40}
                aria-label={t("tasks.groups.name")}
                placeholder={t("tasks.groups.name_placeholder")}
                className="w-32 border border-slate-300 px-2 py-1 text-sm dark:border-slate-700 dark:bg-slate-950"
              />
              <Button
                type="submit"
                variant="primary"
                disabled={busy || !groupName.trim()}
                aria-label={t("tasks.groups.add")}
                title={t("tasks.groups.add")}
                className="px-2 py-1 text-sm"
              >
                ✓
              </Button>
              <Button
                type="button"
                variant="bare"
                onClick={() => setAddingGroup(false)}
                aria-label={t("tasks.details_cancel")}
                title={t("tasks.details_cancel")}
                className="px-2 py-1 text-sm text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
              >
                ×
              </Button>
            </form>
          ) : (
            <Button
              variant="secondary"
              disabled={busy || groups.length >= 12}
              onClick={() => setAddingGroup(true)}
              aria-label={t("tasks.groups.add")}
              title={t("tasks.groups.add")}
              className="border border-slate-300 px-2 py-1 text-sm leading-5 dark:border-slate-700"
            >
              +
            </Button>
        )}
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
            groups={groups}
            members={members}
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
            onAssign={assign}
            onRenameGroup={renameGroup}
            onMoveGroup={moveGroup}
            onDeleteGroup={removeGroup}
            allTasks={items}
            onAddSubtask={addSubtask}
            loadingSubtasks={loadingTasks}
            username={username}
            workspaceID={activeWorkspaceID}
            currentUserID={currentUserID}
            isWorkspaceOwner={activeWorkspace?.role === "owner"}
          />
        ) : view === "list" ? (
          <TaskList
            items={items}
            groups={groups}
            members={members}
            busy={busy}
            onAddTask={add}
            onStatusChange={(item, status) => void moveTask(item, status)}
            onMove={(item, position) =>
              void moveTask(item, item.status, position)
            }
            onMoveGroup={moveGroup}
            onRemove={(id) => void remove(id)}
            onArchive={(id) => void archive(id)}
            onUpdateTask={saveTask}
            onAssign={assign}
            allTasks={items}
            onAddSubtask={addSubtask}
            loadingSubtasks={loadingTasks}
            username={username}
            workspaceID={activeWorkspaceID}
            currentUserID={currentUserID}
            isWorkspaceOwner={activeWorkspace?.role === "owner"}
          />
        ) : (
          <TaskArchive
            items={archivedItems}
            loading={loadingArchive}
            busy={busy}
            username={username}
            workspaceID={activeWorkspaceID}
            currentUserID={currentUserID}
            isWorkspaceOwner={activeWorkspace?.role === "owner"}
            onRestore={(item) => void restore(item)}
            onDelete={(id) => void deleteArchived(id)}
          />
        )}
      </div>
    </div>
  );
}

export function TasksApp() {
  const [user, , userLoading] = useCurrentUser();
  const username = user?.email ?? "";
  const [route, setRoute] = useState<TaskRoute>(
    user ? readTaskRoute(user.email) : readTaskRoute(""),
  );
  const [workspaceContext, setWorkspaceContext] = useState<{
    workspaces: Workspace[];
    active?: Workspace;
  }>({ workspaces: [] });

  const handleWorkspaceContext = useCallback(
    (context: { workspaces: Workspace[]; active?: Workspace }) => {
      setWorkspaceContext(context);
    },
    [],
  );

  // Alihkan URL lama (/tasks) ke format baru (/{username}/tasks) setelah
  // sesi diketahui, agar navigasi langsung dan menu aktif tetap cocok.
  useEffect(() => {
    if (!username) return;
    if (!window.location.pathname.startsWith(`/${username}/`)) {
      const target = `/${username}${window.location.pathname}${window.location.search}${window.location.hash}`;
      window.location.assign(target);
      return;
    }
  }, [username]);

  useEffect(() => {
    const normalize = () => {
      if (!username) return;
      const current = readTaskRoute(username);
      const canonical = canonicalTaskPath(
        username,
        current.view,
        current.workspace,
        window.location.hash,
      );
      if (
        window.location.pathname !== `/${username}/tasks` &&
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
  }, [username]);

  const navigate = (href: string) => {
    const target = new URL(href, window.location.href);
    const basePath = `/${username}/tasks`;
    if (target.pathname !== basePath) {
      window.location.assign(target.href);
      return;
    }
    const requestedView = target.searchParams.get("view");
    const view = isTaskView(requestedView) ? requestedView : "board";
    const workspace =
      target.searchParams.get("workspace") ?? route.workspace ?? "";
    const path = canonicalTaskPath(username, view, workspace, target.hash);
    if (`${window.location.pathname}${window.location.search}${window.location.hash}` !== path) {
      window.history.pushState(null, "", path);
    }
    setRoute({ view, workspace, path });
  };

  const changeWorkspace = (workspaceID: string) => {
    navigate(canonicalTaskPath(username, route.view, workspaceID));
  };

  if (userLoading || !user) {
    return (
      <SiteShell
        title={<PageTitle>{t("app.menu.tasks")}</PageTitle>}
        username={user?.email}
        contentClassName="max-w-7xl"
        rightPanel={<TaskManual />}
        headerTrailing={<UserMenu user={null} loading={true} />}
      >
        <div className="w-full" aria-busy="true">
          <div role="status" aria-busy="true"></div>
        </div>
      </SiteShell>
    );
  }

  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.tasks")}</PageTitle>}
      navPath={route.path}
      username={user.email}
      navHeader={
        <WorkspacePills
          workspaces={workspaceContext.workspaces}
          active={workspaceContext.active}
          onSelect={changeWorkspace}
        />
      }
      onNavigate={navigate}
      contentClassName="max-w-7xl"
      mainClassName="tasks-scroll overflow-x-auto px-4 py-4 sm:px-6 sm:py-6 xl:px-8 xl:py-8"
      rightPanel={<TaskManual />}
      headerTrailing={<UserMenu user={user} loading={userLoading} />}
    >
      <TasksPage
        showHeader={false}
        username={username}
        view={route.view}
        onViewChange={(view) =>
          navigate(canonicalTaskPath(username, view, route.workspace))
        }
        workspaceID={route.workspace}
        onWorkspaceChange={changeWorkspace}
        onWorkspaceContextChange={handleWorkspaceContext}
        currentUserID={user.id}
      />
    </SiteShell>
  );
}
