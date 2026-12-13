import {
  useEffect,
  useMemo,
  useState,
  type DragEvent,
  type FormEvent,
} from "react";
import { IconPencil, IconTrash } from "@tabler/icons-react";
import { t } from "../../index/view/i18n";
import { PageTitle, SiteShell } from "../../index/view/shell";
import { Button } from "../../../components/button";
import { Dropdown } from "../../../components/dropdown";
import { UserMenu, useCurrentUser } from "../../../components/user-menu";
import { AssigneeAvatar } from "../../tasks/view/components/AssigneeAvatar";
import { TaskCreateModal } from "../../tasks/view/components/TaskCreateModal";
import { SprintManual } from "./components/SprintManual";
import { createTask } from "../../tasks/view/api";
import { TASK_STATUS_DOT, type TaskGroup } from "../../tasks/view/types";
import {
  assignTaskMember,
  assignTask,
  createSprint,
  deleteSprint,
  listOverview,
  listTaskGroups,
  listWorkspaceMembers,
  listWorkspaces,
  updateSprint,
} from "./api";
import type {
  Overview,
  Sprint,
  SprintTask,
  Workspace,
  WorkspaceMember,
} from "./types";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function readWorkspaceID() {
  return new URL(window.location.href).searchParams.get("workspace") ?? "";
}

type DropTarget =
  | { kind: "sprint"; sprintID: string }
  | { kind: "backlog" }
  | null;

export function SprintsApp() {
  const [user, , userLoading] = useCurrentUser();
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [members, setMembers] = useState<WorkspaceMember[]>([]);
  const [taskGroups, setTaskGroups] = useState<TaskGroup[]>([]);
  const [workspaceID, setWorkspaceID] = useState(readWorkspaceID);
  const [overview, setOverview] = useState<Overview | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [name, setName] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [editing, setEditing] = useState<Sprint | null>(null);
  const [taskCreationTarget, setTaskCreationTarget] = useState<{
    sprintID: string | null;
  } | null>(null);
  const [draggedTaskID, setDraggedTaskID] = useState<string | null>(null);
  const [dropTarget, setDropTarget] = useState<DropTarget>(null);

  useEffect(() => {
    if (user && window.location.pathname === "/sprints") {
      window.history.replaceState(null, "", `/${user.email}/sprints${window.location.search}`);
    }
  }, [user]);

  useEffect(() => {
    if (!user?.email) return;
    void listWorkspaces(user.email).then((data) => {
      const items = (data.workspaces ?? []) as Workspace[];
      setWorkspaces(items);
      if (!workspaceID && items.length > 0) {
        setWorkspaceID(items[0]?.id ?? "");
      } else if (workspaceID && !items.some((item) => item.id === workspaceID)) {
        setWorkspaceID(items[0]?.id ?? "");
      }
    }).catch((err) => setError(errorMessage(err, t("sprints.error_load"))));
  }, [user?.email]);

  const load = async (id: string) => {
    if (!user?.email || !id) {
      setOverview(null);
      setMembers([]);
      setTaskGroups([]);
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    try {
      const [data, memberData, groupData] = await Promise.all([
        listOverview(user.email, id),
        listWorkspaceMembers(user.email, id),
        listTaskGroups(user.email, id),
      ]);
      setOverview(data);
      setMembers(memberData.members ?? []);
      setTaskGroups(groupData.groups ?? []);
    } catch (err) {
      setError(errorMessage(err, t("sprints.error_load")));
      setOverview(null);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!userLoading) void load(workspaceID);
  }, [user?.email, userLoading, workspaceID]);

  const changeWorkspace = (id: string) => {
    setWorkspaceID(id);
    const url = new URL(window.location.href);
    url.searchParams.set("workspace", id);
    window.history.replaceState(null, "", url.toString());
  };

  const resetForm = () => {
    setEditing(null);
    setName("");
    setStartDate("");
    setEndDate("");
  };

  const submitSprint = async (event: FormEvent) => {
    event.preventDefault();
    if (!user?.email || !workspaceID) return;
    setBusy(true);
    setError("");
    try {
      if (!editing) return;
      await updateSprint(user.email, workspaceID, editing.id, name, startDate, endDate);
      resetForm();
      await load(workspaceID);
    } catch (err) {
      setError(errorMessage(err, t("sprints.error_failed")));
    } finally {
      setBusy(false);
    }
  };

  const submitCreate = async (event: FormEvent) => {
    event.preventDefault();
    if (!user?.email || !workspaceID) return;
    setBusy(true);
    setError("");
    try {
      await createSprint(user.email, workspaceID, name, startDate, endDate);
      resetForm();
      await load(workspaceID);
    } catch (err) {
      setError(errorMessage(err, t("sprints.error_failed")));
    } finally {
      setBusy(false);
    }
  };

  const removeSprint = async (sprint: Sprint) => {
    if (!user?.email || !window.confirm(t("sprints.confirm_delete", { name: sprint.name }))) return;
    setBusy(true);
    setError("");
    try {
      await deleteSprint(user.email, workspaceID, sprint.id);
      await load(workspaceID);
    } catch (err) {
      setError(errorMessage(err, t("sprints.error_failed")));
    } finally {
      setBusy(false);
    }
  };

  const changeTaskSprint = async (
    task: SprintTask,
    sprintID: string | null,
  ) => {
    if (!user?.email) return;
    setBusy(true);
    setError("");
    try {
      await assignTask(user.email, workspaceID, task.id, sprintID);
      await load(workspaceID);
    } catch (err) {
      setError(errorMessage(err, t("sprints.error_failed")));
    } finally {
      setBusy(false);
    }
  };

  const changeTaskAssignee = async (
    task: SprintTask,
    assigneeID: string | null,
  ) => {
    if (!user?.email) return;
    setBusy(true);
    setError("");
    try {
      const { task: updatedTask } = await assignTaskMember(
        user.email,
        workspaceID,
        task.id,
        assigneeID,
      );
      setOverview((current) =>
        current
          ? {
              ...current,
              tasks: current.tasks.map((item) =>
                item.id === updatedTask.id ? updatedTask : item,
              ),
            }
          : current,
      );
    } catch (err) {
      setError(errorMessage(err, t("tasks.assignment.assign_failed")));
    } finally {
      setBusy(false);
    }
  };

  const addTask = async (
    title: string,
    status: string,
    details: string,
    startedAt: string | null,
    dueDate: string | null,
  ) => {
    if (!user?.email || !workspaceID || !taskCreationTarget) return false;
    setBusy(true);
    setError("");
    try {
      const { task } = await createTask(
        user.email,
        title,
        status,
        details,
        workspaceID,
        undefined,
        startedAt,
        dueDate,
      );
      let sprintID: string | null = null;
      if (taskCreationTarget.sprintID) {
        try {
          await assignTask(
            user.email,
            workspaceID,
            task.id,
            taskCreationTarget.sprintID,
          );
          sprintID = taskCreationTarget.sprintID;
        } catch {
          const backlogTask: SprintTask = {
            ...task,
            workspace_id: workspaceID,
            sprint_id: null,
          };
          if (overview) {
            setOverview({
              ...overview,
              tasks: [...overview.tasks, backlogTask],
            });
          } else {
            void load(workspaceID);
          }
          setError(t("sprints.task_created_assign_failed"));
          return true;
        }
      }
      const createdTask: SprintTask = {
        ...task,
        workspace_id: workspaceID,
        sprint_id: sprintID,
      };
      if (overview) {
        setOverview({
          ...overview,
          tasks: [...overview.tasks, createdTask],
        });
      } else {
        void load(workspaceID);
      }
      return true;
    } catch (err) {
      setError(errorMessage(err, t("tasks.error_create")));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const renderTaskStatus = (task: SprintTask) => {
    const group = taskGroups.find((item) => item.id === task.status);
    const label = group
      ? group.is_default
        ? t(`tasks.status.short.${group.id}`)
        : group.name
      : TASK_STATUS_DOT[task.status]
        ? t(`tasks.status.short.${task.status}`)
        : task.status;

    return (
      <span className="inline-flex h-6 max-w-36 items-center gap-1.5 px-1 text-[11px] text-slate-600 dark:text-slate-300">
        <span
          aria-hidden="true"
          className={`h-1.5 w-1.5 shrink-0 rounded-full ${TASK_STATUS_DOT[task.status] ?? "bg-slate-400"}`}
        />
        <span className="truncate">{label}</span>
      </span>
    );
  };

  const renderAssigneeMenu = (task: SprintTask) => (
    <Dropdown
      id={`sprint-task-assignee-${task.id}`}
      ariaLabel={t("tasks.assignment.change", {
        assignee: task.assignee?.email ?? t("tasks.assignment.none"),
      })}
      value={task.assignee?.id ?? ""}
      options={[
        { value: "", label: t("tasks.assignment.none") },
        ...members.map((member) => ({
          value: member.id,
          label: member.email,
        })),
      ]}
      onChange={(value) => void changeTaskAssignee(task, value || null)}
      disabled={busy}
      align="left"
      renderTrigger={(option) => (
        <AssigneeAvatar email={option?.value ? option.label : undefined} />
      )}
      triggerClassName="!max-w-none !border-transparent !p-0.5"
      menuClassName="min-w-44"
    />
  );

  const renderTaskTitle = (task: SprintTask) => (
    <p
      draggable={!busy}
      onDragStart={(event) => {
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData("text/plain", task.id);
        setDraggedTaskID(task.id);
      }}
      onDragEnd={() => {
        setDraggedTaskID(null);
        setDropTarget(null);
      }}
      className="flex min-w-0 cursor-grab items-center gap-1.5 text-sm font-medium active:cursor-grabbing"
    >
      {!busy && (
        <svg
          aria-hidden="true"
          viewBox="0 0 12 12"
          className="h-3 w-3 shrink-0 fill-slate-400"
        >
          <circle cx="3" cy="2" r="1" />
          <circle cx="9" cy="2" r="1" />
          <circle cx="3" cy="6" r="1" />
          <circle cx="9" cy="6" r="1" />
          <circle cx="3" cy="10" r="1" />
          <circle cx="9" cy="10" r="1" />
        </svg>
      )}
      <span className="truncate">{task.title}</span>
    </p>
  );

  const sprints = useMemo(() => {
    const unique = new Map<string, Sprint>();
    for (const sprint of overview?.sprints ?? []) {
      if (!unique.has(sprint.id)) unique.set(sprint.id, sprint);
    }
    return [...unique.values()];
  }, [overview?.sprints]);
  const tasks = useMemo(() => {
    const unique = new Map<string, SprintTask>();
    for (const task of overview?.tasks ?? []) {
      if (!unique.has(task.id)) unique.set(task.id, task);
    }
    return [...unique.values()];
  }, [overview?.tasks]);
  const grouped = useMemo(() => {
    const result = new Map(sprints.map((sprint) => [sprint.id, [] as SprintTask[]]));
    for (const task of tasks) {
      if (task.sprint_id && result.has(task.sprint_id)) {
        result.get(task.sprint_id)?.push(task);
      }
    }
    return result;
  }, [sprints, tasks]);
  const backlog = tasks.filter(
    (task) => !task.sprint_id && task.status === "todo",
  );
  const handleTaskDrop = (
    event: DragEvent<HTMLElement>,
    sprintID: string | null,
  ) => {
    event.preventDefault();
    const taskID = event.dataTransfer.getData("text/plain");
    const task = tasks.find((item) => item.id === taskID);
    setDraggedTaskID(null);
    setDropTarget(null);
    if (task && (task.sprint_id ?? null) !== sprintID) {
      void changeTaskSprint(task, sprintID);
    }
  };

  const navigate = (href: string) => {
    window.location.assign(href);
  };

  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.sprints")}</PageTitle>}
      navPath={window.location.pathname + window.location.search}
      username={user?.email}
      onNavigate={navigate}
      contentClassName="max-w-5xl"
      mainClassName="px-5 py-6 sm:px-7 sm:py-7 lg:px-8"
      rightPanel={<SprintManual />}
      headerTrailing={<UserMenu user={user} loading={userLoading} />}
    >
      <div className="space-y-5">
        <div className="flex flex-wrap items-end gap-3">
          <div className="min-w-60 flex-1">
            <p className="mb-1 text-xs font-semibold text-slate-500 dark:text-slate-400">
              {t("sprints.workspace")}
            </p>
            <Dropdown
              id="sprints-workspace"
              ariaLabel={t("sprints.workspace")}
              value={workspaceID}
              options={workspaces.map((workspace) => ({
                value: workspace.id,
                label: workspace.name,
              }))}
              onChange={changeWorkspace}
              triggerClassName="!h-11 w-full !justify-between !px-3 text-sm"
              menuClassName="w-full"
              align="left"
            />
          </div>
        </div>

        {error && <p role="alert" className="text-sm text-red-600 dark:text-red-400">{error}</p>}

        {!editing && (
        <form onSubmit={submitCreate} className="grid gap-3 border border-slate-200 bg-white p-4 dark:border-slate-800 dark:bg-slate-950 sm:grid-cols-[minmax(0,1fr)_auto_auto_auto]">
          <input
            value={name}
            onChange={(event) => setName(event.target.value)}
            maxLength={80}
            placeholder={t("sprints.name_placeholder")}
            aria-label={t("sprints.name_placeholder")}
            className="h-11 min-w-0 border border-slate-300 px-3 text-sm dark:border-slate-700 dark:bg-slate-950"
          />
          <input type="date" value={startDate} onChange={(event) => setStartDate(event.target.value)} aria-label={t("sprints.start_date")} className="h-11 border border-slate-300 px-3 text-sm dark:border-slate-700 dark:bg-slate-950" />
          <input type="date" value={endDate} onChange={(event) => setEndDate(event.target.value)} aria-label={t("sprints.end_date")} className="h-11 border border-slate-300 px-3 text-sm dark:border-slate-700 dark:bg-slate-950" />
          <div className="flex gap-2">
            <Button type="submit" disabled={busy || !name.trim()}>{t("sprints.create")}</Button>
          </div>
        </form>
        )}

        {loading ? (
          <p role="status" aria-busy="true" className="text-sm text-slate-500 dark:text-slate-400">{t("sprints.loading")}</p>
        ) : (
          <div className="space-y-4" aria-busy={busy}>
            {sprints.length === 0 && (
              <p className="border border-slate-200 px-4 py-5 text-sm text-slate-500 dark:border-slate-800 dark:text-slate-400">{t("sprints.empty")}</p>
            )}
            {sprints.map((sprint) => (
              <section
                key={sprint.id}
                onDragOver={(event) => {
                  if (!draggedTaskID) return;
                  event.preventDefault();
                  event.dataTransfer.dropEffect = "move";
                  setDropTarget({ kind: "sprint", sprintID: sprint.id });
                }}
                onDragLeave={(event) => {
                  const nextTarget = event.relatedTarget;
                  if (
                    !(nextTarget instanceof Node) ||
                    !event.currentTarget.contains(nextTarget)
                  ) {
                      setDropTarget(null);
                  }
                }}
                onDrop={(event) => {
                  if (draggedTaskID) handleTaskDrop(event, sprint.id);
                }}
                className={`border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950${dropTarget?.kind === "sprint" && dropTarget.sprintID === sprint.id ? " ring-2 ring-indigo-500" : ""}`}
              >
                <div className="flex flex-wrap items-start justify-between gap-3 border-b border-slate-200 px-4 py-3 dark:border-slate-800">
                  {editing?.id === sprint.id ? (
                    <form onSubmit={submitSprint} className="flex w-full flex-wrap items-end gap-2">
                      <input
                        value={name}
                        onChange={(event) => setName(event.target.value)}
                        maxLength={80}
                        aria-label={t("sprints.name_placeholder")}
                        className="h-9 min-w-40 flex-1 border border-slate-300 px-3 text-sm dark:border-slate-700 dark:bg-slate-950"
                      />
                      <input type="date" value={startDate} onChange={(event) => setStartDate(event.target.value)} aria-label={t("sprints.start_date")} className="h-9 border border-slate-300 px-2 text-sm dark:border-slate-700 dark:bg-slate-950" />
                      <input type="date" value={endDate} onChange={(event) => setEndDate(event.target.value)} aria-label={t("sprints.end_date")} className="h-9 border border-slate-300 px-2 text-sm dark:border-slate-700 dark:bg-slate-950" />
                      <Button type="submit" disabled={busy || !name.trim()}>{t("sprints.save")}</Button>
                      <Button type="button" variant="secondary" onClick={resetForm}>{t("sprints.cancel")}</Button>
                    </form>
                  ) : (
                    <>
                      <div>
                        <h2 className="font-semibold">{sprint.name}</h2>
                        <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                          {t("sprints.drop_backlog_here")}
                        </p>
                        {(sprint.start_date || sprint.end_date) && (
                          <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">{sprint.start_date ?? "—"} — {sprint.end_date ?? "—"}</p>
                        )}
                      </div>
                      <div className="flex gap-2">
                        <Button
                          type="button"
                          disabled={busy}
                          onClick={() =>
                            setTaskCreationTarget({ sprintID: sprint.id })
                          }
                        >
                          <span aria-hidden="true">+</span> {t("tasks.create_task")}
                        </Button>
                        <Button
                          variant="bare"
                          onClick={() => {
                            setEditing(sprint);
                            setName(sprint.name);
                            setStartDate(sprint.start_date ?? "");
                            setEndDate(sprint.end_date ?? "");
                          }}
                          className="inline-flex items-center gap-1.5"
                        >
                          <IconPencil
                            aria-hidden="true"
                            focusable="false"
                            className="h-4 w-4"
                          />
                          {t("sprints.edit")}
                        </Button>
                        <Button
                          variant="bare"
                          onClick={() => void removeSprint(sprint)}
                          disabled={busy}
                          className="inline-flex items-center gap-1.5"
                        >
                          <IconTrash
                            aria-hidden="true"
                            focusable="false"
                            className="h-4 w-4"
                          />
                          {t("sprints.delete")}
                        </Button>
                      </div>
                    </>
                  )}
                </div>
                <ul className="divide-y divide-slate-200 dark:divide-slate-800">
                  {(grouped.get(sprint.id) ?? []).map((task) => (
                    <li key={task.id} className="flex items-center justify-between gap-3 px-4 py-3">
                      <div className="min-w-0">
                        {renderTaskTitle(task)}
                        <div className="flex items-center gap-2">
                          {renderTaskStatus(task)}
                          {renderAssigneeMenu(task)}
                        </div>
                      </div>
                      <Dropdown
                        id={`sprint-task-${task.id}`}
                        ariaLabel={t("sprints.assign_task", { title: task.title })}
                        value={task.sprint_id ?? ""}
                        options={[
                          { value: "", label: t("sprints.backlog") },
                          ...sprints.map((item) => ({ value: item.id, label: item.name })),
                        ]}
                        onChange={(value) =>
                          void changeTaskSprint(task, value || null)
                        }
                        disabled={busy}
                        align="right"
                        triggerClassName="h-9 !max-w-44 !px-2"
                        menuClassName="min-w-44"
                      />
                    </li>
                  ))}
                  {(grouped.get(sprint.id) ?? []).length === 0 && <li className="px-4 py-3 text-sm text-slate-500 dark:text-slate-400">{t("sprints.no_tasks")}</li>}
                </ul>
              </section>
            ))}

            <section
              onDragOver={(event) => {
                if (!draggedTaskID) return;
                event.preventDefault();
                event.dataTransfer.dropEffect = "move";
                setDropTarget({ kind: "backlog" });
              }}
              onDragLeave={(event) => {
                const nextTarget = event.relatedTarget;
                if (
                  !(nextTarget instanceof Node) ||
                  !event.currentTarget.contains(nextTarget)
                ) {
                  setDropTarget(null);
                }
              }}
              onDrop={(event) => {
                if (draggedTaskID) handleTaskDrop(event, null);
              }}
              className={`border border-slate-200 bg-white dark:border-slate-800 dark:bg-slate-950${dropTarget?.kind === "backlog" ? " ring-2 ring-indigo-500" : ""}`}
            >
              <header className="flex items-center justify-between gap-3 border-b border-slate-200 px-4 py-3 dark:border-slate-800">
                <h2 className="font-semibold">{t("sprints.backlog")}</h2>
                <Button
                  type="button"
                  disabled={busy || !workspaceID}
                  onClick={() => setTaskCreationTarget({ sprintID: null })}
                >
                  <span aria-hidden="true">+</span> {t("tasks.create_task")}
                </Button>
              </header>
              {backlog.length === 0 ? (
                <p className="px-4 py-4 text-sm text-slate-500 dark:text-slate-400">{t("sprints.backlog_empty")}</p>
              ) : (
                <ul className="divide-y divide-slate-200 dark:divide-slate-800">
                  {backlog.map((task) => (
                    <li key={task.id} className="flex items-center justify-between gap-3 px-4 py-3">
                      <div className="min-w-0 flex-1">
                        {renderTaskTitle(task)}
                        <div className="flex items-center gap-2">
                          {renderTaskStatus(task)}
                          {renderAssigneeMenu(task)}
                        </div>
                      </div>
                      <Dropdown
                        id={`backlog-task-${task.id}`}
                        ariaLabel={t("sprints.assign_task", { title: task.title })}
                        value=""
                        options={[
                          { value: "", label: t("sprints.choose_sprint") },
                          ...sprints.map((item) => ({ value: item.id, label: item.name })),
                        ]}
                        onChange={(value) =>
                          void changeTaskSprint(task, value || null)
                        }
                        disabled={busy}
                        align="right"
                        triggerClassName="h-9 !max-w-44 !px-2"
                        menuClassName="min-w-44"
                      />
                    </li>
                  ))}
                </ul>
              )}
            </section>
            {taskCreationTarget && (
              <TaskCreateModal
                status="todo"
                loading={busy}
                onAdd={addTask}
                onCancel={() => setTaskCreationTarget(null)}
              />
            )}
          </div>
        )}
      </div>
    </SiteShell>
  );
}
