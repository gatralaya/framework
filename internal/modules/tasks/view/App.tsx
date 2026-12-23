import {
  useCallback,
  useEffect,
  useMemo,
  useId,
  useRef,
  useState,
  type KeyboardEvent,
  type ReactNode,
} from "react";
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
  listSprints,
} from "./api";
import { t } from "../../../modules/app/view/i18n";
import type { SessionUser } from "../../../components/user-menu";
import { Button } from "../../../components/button";
import { Dropdown } from "../../../components/dropdown";
import { TaskHeader } from "./components/TaskHeader";
import { TaskList } from "./components/TaskList";
import { TaskBoard } from "./components/TaskBoard";
import { TaskArchive } from "./components/TaskArchive";
import {
  ArchiveRetentionForm,
  MobileArchiveRetentionMenu,
} from "./components/ArchiveRetentionForm";
import { TaskLoadingPage } from "./components/TaskLoadingPage";
import { TaskLoadingTransition } from "./components/TaskLoadingTransition";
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
  type TaskSprint,
} from "./types";

type Props = {
  /** Sembunyikan judul internal bila induk sudah menyediakan judul. */
  showHeader?: boolean;
  /** Nilai pencarian yang ditampilkan; URL disimpan dalam bentuk kanonis. */
  query?: string;
  /** Sinkronkan perubahan query pencarian ke route Tasks. */
  onQueryChange?: (query: string) => void;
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
  onSprintsChange?: (sprints: TaskSprint[]) => void;
  sprintFilter?: string;
  onSprintFilterChange?: (filter: string) => void;
  currentUserID?: string;
};

const TASK_TAB_VIEWS = ["board", "list", "archive"] as const;
const TASK_VIEWS = ["backlog", ...TASK_TAB_VIEWS] as const;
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

type TaskRoute = {
  view: TaskView;
  workspace: string;
  query: string;
  sprint: string;
  path: string;
};

export function canonicalTaskQuery(value: string | null | undefined): string {
  return (value ?? "").trim();
}

export function filterTasksByQuery(
  items: TaskItem[],
  query: string | null | undefined,
): TaskItem[] {
  const normalizedQuery = canonicalTaskQuery(query).toLowerCase();
  if (!normalizedQuery) return items;

  return items.filter((item) => {
    const title = typeof item.title === "string" ? item.title : "";
    const details = typeof item.details === "string" ? item.details : "";
    return (
      title.toLowerCase().includes(normalizedQuery) ||
      details.toLowerCase().includes(normalizedQuery)
    );
  });
}

export function filterTasksBySprint(
  items: TaskItem[],
  sprintFilter: string,
): TaskItem[] {
  if (!sprintFilter) return items;
  if (sprintFilter === "backlog") {
    return items.filter((item) => !item.sprint_id && item.status === "todo");
  }
  return items.filter((item) => item.sprint_id === sprintFilter);
}

function isTaskView(value: string | null): value is TaskView {
  return TASK_VIEWS.some((view) => view === value);
}

function readTaskRoute(username: string): TaskRoute {
  const url = new URL(window.location.href);
  const requestedView = url.searchParams.get("view");
  const view = isTaskView(requestedView) ? requestedView : "board";
  const workspace = url.searchParams.get("workspace") ?? "";
  const query = canonicalTaskQuery(url.searchParams.get("q"));
  const sprint =
    view === "archive" || view === "backlog"
      ? ""
      : canonicalTaskQuery(url.searchParams.get("sprint"));
  const basePath = `/${username}/tasks`;
  return {
    view,
    workspace,
    query,
    sprint,
    path:
      url.pathname === basePath
        ? canonicalTaskPath(username, view, workspace, query, url.hash, sprint)
        : `${url.pathname}${url.search}${url.hash}`,
  };
}

function canonicalTaskPath(
  username: string,
  view: TaskView,
  workspace = "",
  query = "",
  hash = "",
  sprint = "",
) {
  const params = new URLSearchParams();
  if (workspace) params.set("workspace", workspace);
  params.set("view", view);
  const canonicalQuery = canonicalTaskQuery(query);
  if (canonicalQuery) params.set("q", canonicalQuery);
  if (view !== "archive" && view !== "backlog" && sprint) params.set("sprint", sprint);
  return `/${username}/tasks?${params.toString()}${hash}`;
}

function taskRouteUsername(pathname: string, fallback: string): string {
  const match = pathname.match(/^\/([^/]+)\/tasks(?:\/|$)/);
  return match?.[1] ?? fallback;
}

export function replaceTaskQueryRoute(
  username: string,
  view: TaskView,
  workspace: string,
  query: string,
  hash = window.location.hash,
  sprint = "",
) {
  const canonicalQuery = canonicalTaskQuery(query);
  const path = canonicalTaskPath(
    username,
    view,
    workspace,
    canonicalQuery,
    hash,
    sprint,
  );
  if (`${window.location.pathname}${window.location.search}${window.location.hash}` !== path) {
    window.history.replaceState(null, "", path);
  }
  return canonicalQuery;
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

function TaskSprintFilter({
  sprints,
  value,
  onChange,
}: {
  sprints: TaskSprint[];
  value: string;
  onChange: (value: string) => void;
}) {
  const id = useId();
  const options = [
    { value: "", label: t("tasks.sprint_filter.all") },
    { value: "backlog", label: t("tasks.sprint_filter.backlog") },
    ...sprints.map((sprint) => ({ value: sprint.id, label: sprint.name })),
  ];

  return (
    <label className="flex items-center gap-2 whitespace-nowrap text-xs font-medium text-slate-600 dark:text-slate-300">
      <span className="hidden sm:inline">{t("tasks.sprint_filter.label")}</span>
      <Dropdown
        id={`tasks-sprint-filter-${id}`}
        ariaLabel={t("tasks.sprint_filter.label")}
        value={value}
        options={options}
        onChange={onChange}
        align="right"
        triggerClassName="h-9 max-w-32 justify-between px-2 text-sm sm:max-w-40"
        menuClassName="max-h-64 overflow-y-auto"
        renderTrigger={(option) => (
          <span className="truncate">{option?.label}</span>
        )}
      />
    </label>
  );
}

export function TasksPage({
  showHeader = true,
  query = "",
  onQueryChange = () => {},
  username = "",
  view = "board",
  onViewChange = () => {},
  workspaceID,
  onWorkspaceChange = () => {},
  onWorkspaceContextChange,
  onSprintsChange,
  sprintFilter = "",
  onSprintFilterChange = () => {},
  currentUserID,
}: Props = {}) {
  const [items, setItems] = useState<TaskItem[]>([]);
  const [groups, setGroups] = useState<TaskGroup[]>([]);
  const [selectedSprint, setSelectedSprint] = useState(sprintFilter);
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
  const lastFetchedWorkspaceRef = useRef("");
  const [workspaceReady, setWorkspaceReady] = useState(false);
  const [loadingArchive, setLoadingArchive] = useState(view === "archive");
  const lastFetchedArchiveWorkspaceRef = useRef("");
  const [addingGroup, setAddingGroup] = useState(false);
  const [groupName, setGroupName] = useState("");
  const [listCollapsed, setListCollapsed] = useState<Record<string, boolean>>(
    {},
  );
  const [listSearchCollapsed, setListSearchCollapsed] = useState<
    Record<string, boolean> | null
  >(null);

  const activeWorkspace = workspaces.find(
    (workspace) => workspace.id === activeWorkspaceID,
  );
  const normalizedQuery = canonicalTaskQuery(query);
  const searchActive = normalizedQuery.length > 0;
  const sprintFilteredItems = useMemo(
    () =>
      view === "archive"
        ? items
        : view === "backlog"
          ? items.filter(
              (item) => !item.sprint_id && item.status === "todo",
            )
          : filterTasksBySprint(items, selectedSprint),
    [items, selectedSprint, view],
  );
  const filteredItems = useMemo(
    () => filterTasksByQuery(sprintFilteredItems, normalizedQuery),
    [sprintFilteredItems, normalizedQuery],
  );
  const matchingGroupIDs = useMemo(
    () => new Set(filteredItems.map((item) => item.status)),
    [filteredItems],
  );
  const searchEmpty =
    searchActive && sprintFilteredItems.length > 0 && filteredItems.length === 0;
  const filteredArchivedItems = useMemo(
    () => filterTasksByQuery(archivedItems, normalizedQuery),
    [archivedItems, normalizedQuery],
  );
  const archiveSearchEmpty =
    searchActive &&
    archivedItems.length > 0 &&
    filteredArchivedItems.length === 0;

  useEffect(() => {
    setListCollapsed((current) => {
      let changed = false;
      const next = { ...current };
      for (const group of groups) {
        if (!(group.id in next)) {
          next[group.id] = group.id !== "todo";
          changed = true;
        }
      }
      return changed ? next : current;
    });
  }, [groups]);

  useEffect(() => {
    if (!searchActive) {
      setListSearchCollapsed(null);
      return;
    }

    setListSearchCollapsed((current) => {
      const next = current ? { ...current } : { ...listCollapsed };
      let changed = current === null;
      for (const group of groups) {
        if (!(group.id in next)) {
          next[group.id] = listCollapsed[group.id] ?? true;
          changed = true;
        }
        if (matchingGroupIDs.has(group.id) && next[group.id]) {
          next[group.id] = false;
          changed = true;
        }
      }
      return changed ? next : current;
    });
  }, [groups, listCollapsed, matchingGroupIDs, searchActive]);

  const handleListCollapseChange = (groupID: string, collapsed: boolean) => {
    if (searchActive) {
      setListSearchCollapsed((current) => ({
        ...listCollapsed,
        ...current,
        [groupID]: collapsed,
      }));
      return;
    }
    setListCollapsed((current) => ({ ...current, [groupID]: collapsed }));
  };

  useEffect(() => {
    if (!workspaceReady) return;
    onWorkspaceContextChange?.({ workspaces, active: activeWorkspace });
  }, [workspaces, activeWorkspace, onWorkspaceContextChange]);

  useEffect(() => {
    setActiveWorkspaceID(workspaceID ?? "");
  }, [workspaceID]);

  useEffect(() => {
    setSelectedSprint(sprintFilter);
  }, [sprintFilter]);

  useEffect(() => {
    if (!username || !workspaceReady || !activeWorkspaceID) {
      onSprintsChange?.([]);
      return;
    }
    let cancelled = false;
    listSprints(username, activeWorkspaceID)
      .then((data) => {
        if (cancelled) return;
        const next = data.sprints ?? [];
        onSprintsChange?.(next);
        setSelectedSprint((current) => {
          if (
            current &&
            current !== "backlog" &&
            !next.some((sprint) => sprint.id === current)
          ) {
            onSprintFilterChange("");
            return "";
          }
          return current;
        });
      })
      .catch(() => {
        if (!cancelled) {
          onSprintsChange?.([]);
          setSelectedSprint((current) => {
            if (current && current !== "backlog") {
              onSprintFilterChange("");
              return "";
            }
            return current;
          });
        }
      });
    return () => {
      cancelled = true;
    };
  }, [username, activeWorkspaceID, workspaceReady, onSprintsChange]);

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
    if (activeWorkspaceID === lastFetchedWorkspaceRef.current) {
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
        lastFetchedWorkspaceRef.current = activeWorkspaceID;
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
    if (activeWorkspaceID === lastFetchedArchiveWorkspaceRef.current) {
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
        lastFetchedArchiveWorkspaceRef.current = activeWorkspaceID;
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
    if (status !== "todo") {
      setError(t("err.task_status_requires_sprint"));
      return false;
    }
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
    if (!item.sprint_id && status !== item.status) {
      setError(t("err.task_status_requires_sprint"));
      return;
    }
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
    const currentIndex = TASK_TAB_VIEWS.indexOf(
      current as (typeof TASK_TAB_VIEWS)[number],
    );
    const nextIndex =
      event.key === "Home"
        ? 0
        : event.key === "End"
          ? TASK_TAB_VIEWS.length - 1
          : (currentIndex +
              (event.key === "ArrowRight" ? 1 : -1) +
              TASK_TAB_VIEWS.length) %
            TASK_TAB_VIEWS.length;
    const next = TASK_TAB_VIEWS[nextIndex];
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
      <div className="mb-4 flex flex-col items-stretch gap-2.5 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between sm:gap-3">
        <div
          role="tablist"
          aria-label={t("tasks.views")}
          className="grid grid-cols-3 gap-1 rounded border border-slate-200 bg-slate-100 p-1 sm:inline-flex sm:w-auto dark:border-slate-800 dark:bg-slate-900"
        >
          {TASK_TAB_VIEWS.map((tab) => (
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
              className={`min-w-0 rounded px-1.5 py-2 text-[11px] font-medium sm:px-3 sm:py-1.5 sm:text-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
                view === tab
                  ? "bg-white text-slate-900 shadow-sm dark:bg-slate-800 dark:text-white"
                  : "text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
              }`}
            >
              {t(`tasks.view.${tab}`)}
            </button>
          ))}
        </div>
        <div className="flex w-full items-center gap-2 sm:ml-auto sm:min-w-48 sm:max-w-xs sm:flex-1">
          <div className="relative flex min-w-0 flex-1 items-center">
            <input
              type="search"
              value={query}
              onChange={(event) => onQueryChange(event.currentTarget.value)}
              aria-label={t("tasks.search.label")}
              placeholder={t("tasks.search.placeholder")}
              className="h-9 w-full rounded border border-slate-300 bg-white px-3 pr-9 text-sm text-slate-800 placeholder:text-slate-400 focus:border-indigo-500 focus:outline-none focus:ring-2 focus:ring-indigo-500/30 dark:border-slate-700 dark:bg-slate-950 dark:text-slate-100"
            />
            {query.length > 0 && (
              <Button
                type="button"
                variant="bare"
                onClick={() => onQueryChange("")}
                aria-label={t("tasks.search.clear")}
                title={t("tasks.search.clear")}
                className="absolute right-0 inline-flex h-9 w-9 items-center justify-center p-0 text-slate-500 hover:text-slate-800 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-400 dark:hover:text-slate-200"
              >
                <span aria-hidden="true">×</span>
              </Button>
            )}
          </div>
          {view === "archive" && !loadingArchive && (
            <div className="shrink-0 sm:hidden">
              <MobileArchiveRetentionMenu
                settings={archiveSettings}
                busy={busy}
                onSaveSettings={saveArchiveSettings}
              />
            </div>
          )}
        </div>
        {view === "archive" ? (
          !loadingArchive && (
            <ArchiveRetentionForm
              settings={archiveSettings}
              busy={busy}
              onSaveSettings={saveArchiveSettings}
            />
          )
        ) : view === "backlog" ? null : addingGroup ? (
            <form
              className="flex w-full items-center gap-2 sm:ml-auto sm:w-auto"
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
                className="h-9 w-40 border border-slate-300 px-2 text-sm dark:border-slate-700 dark:bg-slate-950"
              />
              <Button
                type="submit"
                variant="primary"
                disabled={busy || !groupName.trim()}
                aria-label={t("tasks.groups.add")}
                title={t("tasks.groups.add")}
                className="h-9 px-2 text-sm"
              >
                ✓
              </Button>
              <Button
                type="button"
                variant="bare"
                onClick={() => setAddingGroup(false)}
                aria-label={t("tasks.details_cancel")}
                title={t("tasks.details_cancel")}
                className="h-9 px-2 text-sm text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200"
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
              className="inline-flex h-9 w-full items-center justify-center gap-2 border border-slate-300 px-3 text-xs font-medium leading-none sm:ml-auto sm:w-auto dark:border-slate-700"
            >
              <span aria-hidden="true">+</span>
              <span>{t("tasks.groups.add")}</span>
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
        aria-label={view === "backlog" ? t("tasks.view.backlog") : undefined}
        aria-labelledby={view === "backlog" ? undefined : `tasks-tab-${view}`}
        tabIndex={0}
      >
        <TaskLoadingTransition
          loading={loadingTasks || (view === "archive" && loadingArchive)}
          view={view}
        >
          {view === "board" ? (
            <TaskBoard
              items={filteredItems}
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
              searchEmpty={searchEmpty}
              onAddSubtask={addSubtask}
              loadingSubtasks={loadingTasks}
              username={username}
              workspaceID={activeWorkspaceID}
              currentUserID={currentUserID}
              isWorkspaceOwner={activeWorkspace?.role === "owner"}
            />
          ) : view === "list" ? (
            <TaskList
              items={filteredItems}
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
              searching={searchActive && items.length > 0}
              searchEmpty={searchEmpty}
              collapsedState={
                searchActive
                  ? (listSearchCollapsed ?? listCollapsed)
                  : listCollapsed
              }
              onCollapsedChange={handleListCollapseChange}
              onAddSubtask={addSubtask}
              loadingSubtasks={loadingTasks}
              username={username}
              workspaceID={activeWorkspaceID}
              currentUserID={currentUserID}
              isWorkspaceOwner={activeWorkspace?.role === "owner"}
            />
          ) : view === "backlog" ? (
            <TaskList
              items={filteredItems}
              groups={groups.filter((group) => group.id === "todo")}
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
              searching={searchActive && items.length > 0}
              searchEmpty={searchEmpty}
              collapsedState={
                searchActive
                  ? (listSearchCollapsed ?? listCollapsed)
                  : { ...listCollapsed, todo: false }
              }
              onCollapsedChange={handleListCollapseChange}
              onAddSubtask={addSubtask}
              loadingSubtasks={loadingTasks}
              username={username}
              workspaceID={activeWorkspaceID}
              currentUserID={currentUserID}
              isWorkspaceOwner={activeWorkspace?.role === "owner"}
            />
          ) : (
            <TaskArchive
              items={filteredArchivedItems}
              loading={loadingArchive}
              busy={busy}
              username={username}
              workspaceID={activeWorkspaceID}
              currentUserID={currentUserID}
              isWorkspaceOwner={activeWorkspace?.role === "owner"}
              searchEmpty={archiveSearchEmpty}
              onRestore={(item) => void restore(item)}
              onDelete={(id) => void deleteArchived(id)}
            />
          )}
        </TaskLoadingTransition>
      </div>
    </div>
  );
}

export function TasksApp({
  user,
  userLoading,
  onNavigate,
  setHeaderActions,
}: {
  user: SessionUser | null;
  userLoading: boolean;
  onNavigate?: (href: string) => void;
  setHeaderActions?: (actions: ReactNode | null) => void;
}) {
  const username = user?.email ?? "";
  const [route, setRoute] = useState<TaskRoute>(
    () => readTaskRoute(taskRouteUsername(window.location.pathname, username)),
  );
  const [queryInput, setQueryInput] = useState(route.query);
  const [workspaceContext, setWorkspaceContext] = useState<{
    workspaces: Workspace[];
    active?: Workspace;
  }>({ workspaces: [] });
  const [sprints, setSprints] = useState<TaskSprint[]>([]);

  const handleWorkspaceContext = useCallback(
    (context: { workspaces: Workspace[]; active?: Workspace }) => {
      setWorkspaceContext(context);
    },
    [],
  );

  const handleSprintsChange = useCallback((nextSprints: TaskSprint[]) => {
    setSprints(nextSprints);
  }, []);

  // Alihkan URL lama (/tasks) ke format baru (/{username}/tasks) setelah
  // sesi diketahui, agar navigasi langsung dan menu aktif tetap cocok.
  useEffect(() => {
    if (!username) return;
    const routeUsername = taskRouteUsername(window.location.pathname, username);
    if (!window.location.pathname.startsWith(`/${routeUsername}/`)) {
      const target = `/${routeUsername}${window.location.pathname}${window.location.search}${window.location.hash}`;
      window.location.assign(target);
      return;
    }
  }, [username]);

  useEffect(() => {
    const normalize = () => {
      if (!username) return;
      const routeUsername = taskRouteUsername(window.location.pathname, username);
      const current = readTaskRoute(routeUsername);
      const canonical = canonicalTaskPath(
        routeUsername,
        current.view,
        current.workspace,
        current.query,
        window.location.hash,
        current.sprint,
      );
      if (
        `${window.location.pathname}${window.location.search}${window.location.hash}` !==
        canonical
      ) {
        window.history.replaceState(null, "", canonical);
        current.path = canonical;
      }
      setRoute(current);
      setQueryInput(current.query);
    };
    normalize();
    window.addEventListener("popstate", normalize);
    return () => window.removeEventListener("popstate", normalize);
  }, [username]);

  const navigate = (href: string) => {
    const target = new URL(href, window.location.href);
    const routeUsername = taskRouteUsername(window.location.pathname, username);
    const basePath = `/${routeUsername}/tasks`;
    if (target.pathname !== basePath) {
      if (onNavigate) onNavigate(target.pathname + target.search + target.hash);
      else window.location.assign(target.href);
      return;
    }
    const requestedView = target.searchParams.get("view");
    const view = isTaskView(requestedView) ? requestedView : "board";
    const workspace =
      target.searchParams.get("workspace") ?? route.workspace ?? "";
    const query = target.searchParams.has("q")
      ? canonicalTaskQuery(target.searchParams.get("q"))
      : route.query;
    const sprint =
      target.searchParams.has("sprint")
        ? canonicalTaskQuery(target.searchParams.get("sprint"))
        : "";
    const path = canonicalTaskPath(
      routeUsername,
      view,
      workspace,
      query,
      target.hash,
      sprint,
    );
    if (`${window.location.pathname}${window.location.search}${window.location.hash}` !== path) {
      window.history.pushState(null, "", path);
    }
    setRoute({ view, workspace, query, sprint, path });
    setQueryInput(query);
  };

  const changeWorkspace = (workspaceID: string) => {
    navigate(
      canonicalTaskPath(
        taskRouteUsername(window.location.pathname, username),
        route.view,
        workspaceID,
        route.query,
        window.location.hash,
      ),
    );
  };

  const changeSprint = useCallback(
    (sprint: string) => {
      const path = canonicalTaskPath(
        taskRouteUsername(window.location.pathname, username),
        route.view,
        route.workspace,
        route.query,
        window.location.hash,
        sprint,
      );
      if (`${window.location.pathname}${window.location.search}${window.location.hash}` !== path) {
        window.history.replaceState(null, "", path);
      }
      setRoute((current) => ({ ...current, sprint, path }));
    },
    [route.query, route.view, route.workspace, username],
  );

  useEffect(() => {
    if (!setHeaderActions) return;
    setHeaderActions(
      route.view !== "archive" && route.view !== "backlog" ? (
        <TaskSprintFilter
          sprints={sprints}
          value={route.sprint}
          onChange={changeSprint}
        />
      ) : null,
    );
  }, [
    route.query,
    route.sprint,
    route.view,
    route.workspace,
    changeSprint,
    sprints,
    setHeaderActions,
  ]);

  const changeQuery = (query: string) => {
    setQueryInput(query);
    const canonicalQuery = replaceTaskQueryRoute(
      taskRouteUsername(window.location.pathname, username),
      route.view,
      route.workspace,
      query,
      window.location.hash,
      route.sprint,
    );
    const path = canonicalTaskPath(
      taskRouteUsername(window.location.pathname, username),
      route.view,
      route.workspace,
      canonicalQuery,
      window.location.hash,
      route.sprint,
    );
    setRoute((current) => ({
      ...current,
      query: canonicalQuery,
      path,
    }));
  };

  if (userLoading || !user) {
    return <TaskLoadingPage view={route.view} />;
  }

  return (
    <>
      {!setHeaderActions && (
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <WorkspacePills
            workspaces={workspaceContext.workspaces}
            active={workspaceContext.active}
            onSelect={changeWorkspace}
          />
          {route.view !== "archive" && route.view !== "backlog" && (
            <TaskSprintFilter
              sprints={sprints}
              value={route.sprint}
              onChange={changeSprint}
            />
          )}
        </div>
      )}
      <TasksPage
        showHeader={false}
        username={username}
        view={route.view}
        query={queryInput}
        onQueryChange={changeQuery}
        onViewChange={(view) =>
          navigate(
            canonicalTaskPath(
              taskRouteUsername(window.location.pathname, username),
              view,
              route.workspace,
              route.query,
              window.location.hash,
              view === "archive" ? "" : route.sprint,
            ),
          )
        }
        workspaceID={route.workspace}
        onWorkspaceChange={changeWorkspace}
        onWorkspaceContextChange={handleWorkspaceContext}
        onSprintsChange={handleSprintsChange}
        sprintFilter={route.sprint}
        onSprintFilterChange={changeSprint}
        currentUserID={user.id}
      />
    </>
  );
}
