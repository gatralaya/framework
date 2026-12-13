import { useEffect, useState } from "react";
import { t } from "../../index/view/i18n";
import { PageTitle, SiteShell } from "../../index/view/shell";
import { UserMenu, useCurrentUser } from "../../../components/user-menu";
import { WorkspacePills } from "../../workspaces/view/components/WorkspacePills";
import {
  listOverview,
  listWorkspaces,
  assignTask,
  updateSprintSchedule,
  updateTaskSchedule,
} from "./api";
import { GanttChart } from "./components/GanttChart";
import { PlanManual } from "./components/PlanManual";
import { TaskCreateModal } from "../../tasks/view/components/TaskCreateModal";
import { createTask } from "../../tasks/view/api";
import type { TaskStatus } from "../../tasks/view/types";
import type { TimelineUnit } from "./gantt";
import type { Sprint, SprintTask, Workspace } from "./types";

function errorMessage(error: unknown, fallback: string) {
  return error instanceof Error ? error.message : fallback;
}

function shiftDateByPeriod(
  value: string,
  deltaPeriods: number,
  unit: TimelineUnit,
  customDays: number,
  dateOnly: boolean,
) {
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return null;
  if (unit === "day" || unit === "week" || unit === "custom") {
    const days =
      unit === "week" ? 7 : unit === "custom" ? customDays : 1;
    date.setUTCDate(date.getUTCDate() + deltaPeriods * days);
  } else {
    const months =
      unit === "month"
        ? 1
        : unit === "quarter"
          ? 3
          : unit === "semester"
            ? 6
            : 12;
    date.setUTCMonth(date.getUTCMonth() + deltaPeriods * months);
  }
  const iso = date.toISOString();
  return dateOnly ? iso.slice(0, 10) : iso;
}

function readWorkspaceID() {
  return new URL(window.location.href).searchParams.get("workspace") ?? "";
}

export function PlanApp() {
  const [user, , userLoading] = useCurrentUser();
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [workspaceID, setWorkspaceID] = useState(readWorkspaceID);
  const [sprints, setSprints] = useState<Sprint[]>([]);
  const [tasks, setTasks] = useState<SprintTask[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [taskCreationTarget, setTaskCreationTarget] =
    useState<Sprint | null>(null);

  useEffect(() => {
    if (user && window.location.pathname === "/plan") {
      window.history.replaceState(
        null,
        "",
        `/${user.email}/plan${window.location.search}`,
      );
    }
  }, [user]);

  useEffect(() => {
    if (!user?.email) return;
    void listWorkspaces(user.email)
      .then((data) => {
        const items = data.workspaces ?? [];
        setWorkspaces(items);
        setWorkspaceID((current) => {
          if (current && items.some((item) => item.id === current)) return current;
          const fallback =
            items.find((item) => item.type === "personal") ?? items[0];
          return fallback?.id ?? "";
        });
      })
      .catch((err) => {
        setError(errorMessage(err, t("plan.error_load")));
        setLoading(false);
      });
  }, [user?.email]);

  useEffect(() => {
    if (!user?.email || !workspaceID) {
      setSprints([]);
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    void listOverview(user.email, workspaceID)
      .then((data) => {
        setSprints(data.sprints ?? []);
        setTasks(data.tasks ?? []);
      })
      .catch((err) => {
        setError(errorMessage(err, t("plan.error_load")));
        setSprints([]);
        setTasks([]);
      })
      .finally(() => setLoading(false));
  }, [user?.email, workspaceID]);

  const changeWorkspace = (id: string) => {
    setWorkspaceID(id);
    const url = new URL(window.location.href);
    url.searchParams.set("workspace", id);
    window.history.replaceState(null, "", url.toString());
  };

  const moveTask = async (
    task: SprintTask,
    deltaPeriods: number,
    unit: TimelineUnit,
    customDays: number,
  ) => {
    if (!user?.email || !task.started_at || !task.due_date || busy) return;
    const startedAt = shiftDateByPeriod(
      task.started_at,
      deltaPeriods,
      unit,
      customDays,
      false,
    );
    const dueDate = shiftDateByPeriod(
      task.due_date,
      deltaPeriods,
      unit,
      customDays,
      false,
    );
    if (!startedAt || !dueDate) return;

    await setTaskSchedule(task, startedAt, dueDate);
  };

  const resizeTask = async (
    task: SprintTask,
    edge: "start" | "end",
    deltaPeriods: number,
    unit: TimelineUnit,
    customDays: number,
  ) => {
    if (!user?.email || !task.started_at || !task.due_date || busy) return;
    const shifted = shiftDateByPeriod(
      edge === "start" ? task.started_at : task.due_date,
      deltaPeriods,
      unit,
      customDays,
      false,
    );
    if (!shifted) return;
    await setTaskSchedule(
      task,
      edge === "start" ? shifted : task.started_at,
      edge === "end" ? shifted : task.due_date,
    );
  };

  const setTaskSchedule = async (
    task: SprintTask,
    startedAt: string,
    dueDate: string,
  ) => {
    if (!user?.email || busy) return;
    const previous = task;
    const optimistic = { ...task, started_at: startedAt, due_date: dueDate };
    setTasks((current) =>
      current.map((item) => (item.id === task.id ? optimistic : item)),
    );
    setBusy(true);
    setError("");
    try {
      const data = await updateTaskSchedule(
        user.email,
        workspaceID,
        task.id,
        startedAt,
        dueDate,
      );
      setTasks((current) =>
        current.map((item) =>
          item.id === task.id ? data.task : item,
        ),
      );
    } catch (err) {
      setTasks((current) =>
        current.map((item) => (item.id === task.id ? previous : item)),
      );
      setError(errorMessage(err, t("plan.error_save")));
    } finally {
      setBusy(false);
    }
  };

  const moveSprint = async (
    sprint: Sprint,
    deltaPeriods: number,
    unit: TimelineUnit,
    customDays: number,
  ) => {
    if (!user?.email || !sprint.start_date || !sprint.end_date || busy) return;
    const startDate = shiftDateByPeriod(
      sprint.start_date,
      deltaPeriods,
      unit,
      customDays,
      true,
    );
    const endDate = shiftDateByPeriod(
      sprint.end_date,
      deltaPeriods,
      unit,
      customDays,
      true,
    );
    if (!startDate || !endDate) return;

    await setSprintSchedule(sprint, startDate, endDate);
  };

  const resizeSprint = async (
    sprint: Sprint,
    edge: "start" | "end",
    deltaPeriods: number,
    unit: TimelineUnit,
    customDays: number,
  ) => {
    if (!user?.email || !sprint.start_date || !sprint.end_date || busy) return;
    const shifted = shiftDateByPeriod(
      edge === "start" ? sprint.start_date : sprint.end_date,
      deltaPeriods,
      unit,
      customDays,
      true,
    );
    if (!shifted) return;
    await setSprintSchedule(
      sprint,
      edge === "start" ? shifted : sprint.start_date,
      edge === "end" ? shifted : sprint.end_date,
    );
  };

  const setSprintSchedule = async (
    sprint: Sprint,
    startDate: string,
    endDate: string,
  ) => {
    if (!user?.email || busy) return;
    const previous = sprint;
    const optimistic = {
      ...sprint,
      start_date: startDate,
      end_date: endDate,
    };
    setSprints((current) =>
      current.map((item) => (item.id === sprint.id ? optimistic : item)),
    );
    setBusy(true);
    setError("");
    try {
      const data = await updateSprintSchedule(
        user.email,
        workspaceID,
        sprint.id,
        startDate,
        endDate,
      );
      setSprints((current) =>
        current.map((item) =>
          item.id === sprint.id ? data.sprint : item,
        ),
      );
    } catch (err) {
      setSprints((current) =>
        current.map((item) => (item.id === sprint.id ? previous : item)),
      );
      setError(errorMessage(err, t("plan.error_save")));
    } finally {
      setBusy(false);
    }
  };

  const moveTaskToSprint = async (
    task: SprintTask,
    sprintID: string,
  ) => {
    if (!user?.email || busy) return;
    const previous = task;
    setTasks((current) =>
      current.map((item) =>
        item.id === task.id ? { ...item, sprint_id: sprintID } : item,
      ),
    );
    setBusy(true);
    setError("");
    try {
      await assignTask(user.email, workspaceID, task.id, sprintID);
    } catch (err) {
      setTasks((current) =>
        current.map((item) => (item.id === task.id ? previous : item)),
      );
      setError(errorMessage(err, t("plan.error_save")));
    } finally {
      setBusy(false);
    }
  };

  const addTaskToSprint = async (
    title: string,
    status: string,
    details: string,
    startedAt: string | null,
    dueDate: string | null,
  ) => {
    if (!user?.email || !taskCreationTarget) return false;
    setBusy(true);
    setError("");
    try {
      const { task } = await createTask(
        user.email,
        title,
        status as TaskStatus,
        details,
        workspaceID,
        undefined,
        startedAt,
        dueDate,
      );
      await assignTask(
        user.email,
        workspaceID,
        task.id,
        taskCreationTarget.id,
      );
      setTasks((current) => [
        ...current,
        {
          id: task.id,
          workspace_id: task.workspace_id ?? workspaceID,
          sprint_id: taskCreationTarget.id,
          title: task.title,
          status: task.status,
          started_at: task.started_at ?? null,
          due_date: task.due_date ?? null,
          archived_at: task.archived_at ?? null,
        },
      ]);
      setTaskCreationTarget(null);
      return true;
    } catch (err) {
      setError(errorMessage(err, t("tasks.error_create")));
      return false;
    } finally {
      setBusy(false);
    }
  };

  const activeWorkspace = workspaces.find(
    (workspace) => workspace.id === workspaceID,
  );

  if (userLoading || !user) {
    return (
      <SiteShell
        title={<PageTitle>{t("app.menu.plan")}</PageTitle>}
        username={user?.email}
        contentClassName="h-full max-w-5xl"
        headerTrailing={<UserMenu user={null} loading={true} />}
      >
        <div role="status" aria-busy="true" className="w-full" />
      </SiteShell>
    );
  }

  return (
    <SiteShell
      title={<PageTitle>{t("app.menu.plan")}</PageTitle>}
      navPath={window.location.pathname + window.location.search}
      username={user.email}
      navHeader={
        <WorkspacePills
          workspaces={workspaces}
          active={activeWorkspace}
          onSelect={changeWorkspace}
        />
      }
      onNavigate={(href) => window.location.assign(href)}
      contentClassName="h-full max-w-5xl"
      mainClassName="px-3 py-4 sm:px-7 sm:py-7 lg:px-8"
      rightPanel={<PlanManual />}
      headerTrailing={<UserMenu user={user} loading={userLoading} />}
    >
      <div className="space-y-5">
        {error && (
          <p role="alert" className="text-sm text-red-600 dark:text-red-400">
            {error}
          </p>
        )}

        {busy && (
          <p role="status" aria-busy="true" className="text-sm text-slate-500 dark:text-slate-400">
            {t("plan.saving")}
          </p>
        )}

        {loading ? (
          <p
            role="status"
            aria-busy="true"
            className="text-sm text-slate-500 dark:text-slate-400"
          >
            {t("plan.loading")}
          </p>
        ) : sprints.length === 0 ? (
          <p className="border border-slate-200 px-4 py-5 text-sm text-slate-500 dark:border-slate-800 dark:text-slate-400">
            {t("plan.empty")}
          </p>
        ) : (
          <GanttChart
            sprints={sprints}
            tasks={tasks}
            username={user.email}
            workspaceID={workspaceID}
            busy={busy}
            onMoveTask={moveTask}
            onMoveSprint={moveSprint}
            onResizeTask={resizeTask}
            onResizeSprint={resizeSprint}
            onSetTaskSchedule={setTaskSchedule}
            onSetSprintSchedule={setSprintSchedule}
            onCreateTask={setTaskCreationTarget}
            onMoveTaskToSprint={moveTaskToSprint}
          />
        )}
        {taskCreationTarget && (
          <TaskCreateModal
            status="todo"
            loading={busy}
            onAdd={addTaskToSprint}
            onCancel={() => setTaskCreationTarget(null)}
          />
        )}
      </div>
    </SiteShell>
  );
}
