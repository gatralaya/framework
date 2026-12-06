import { useState, useEffect } from "react";
import { listTasks, createTask, updateTask, deleteTask } from "./api";
import { t } from "../../../modules/index/view/i18n";
import { TaskHeader } from "./components/TaskHeader";
import { TaskForm } from "./components/TaskForm";
import { TaskList, type TaskItem } from "./components/TaskList";

type Props = {
  /** Sembunyikan header internal bila induk sudah menyediakan judul (mis. /app). */
  showHeader?: boolean;
};

export function TasksPage({ showHeader = true }: Props = {}) {
  const [items, setItems] = useState<TaskItem[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [loadingTasks, setLoadingTasks] = useState(true);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const data = await listTasks();
        if (!cancelled) setItems(data.tasks || []);
      } catch (err: unknown) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : t("tasks.error_load"));
        }
      } finally {
        if (!cancelled) setLoadingTasks(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const add = async (title: string) => {
    setError("");
    setLoading(true);
    try {
      const data = await createTask(title);
      setItems((current) => [data.task, ...current]);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.error_create"));
    } finally {
      setLoading(false);
    }
  };

  const toggle = async (item: TaskItem) => {
    setLoading(true);
    try {
      const data = await updateTask(item.id, { done: !item.done });
      setItems((current) =>
        current.map((i) =>
          i.id === item.id
            ? { ...i, done: data.task.done, updated_at: data.task.updated_at }
            : i,
        ),
      );
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.error_update"));
    } finally {
      setLoading(false);
    }
  };

  const remove = async (id: string) => {
    setLoading(true);
    try {
      await deleteTask(id);
      setItems((current) => current.filter((i) => i.id !== id));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("tasks.error_delete"));
    } finally {
      setLoading(false);
    }
  };

  const saveTask = async (
    item: TaskItem,
    updates: { title: string; details: string },
  ) => {
    setError("");
    const data = await updateTask(item.id, updates);
    setItems((current) =>
      current.map((i) =>
        i.id === item.id
          ? {
              ...i,
              title: data.task.title,
              details: data.task.details,
              updated_at: data.task.updated_at,
            }
          : i,
      ),
    );
  };

  return (
    <div className="w-full">
      {loadingTasks ? (
        <div
          role="status"
          aria-label={t("auth.form.loading")}
          aria-busy="true"
          className="animate-pulse"
        >
          {showHeader && (
            <div className="mb-4 flex items-center justify-between">
              <div className="h-7 w-28 rounded-none bg-slate-200 dark:bg-slate-800"></div>
              <div className="h-8 w-16 rounded-none bg-slate-200 dark:bg-slate-800"></div>
            </div>
          )}
          <div className="mb-4 flex gap-2">
            <div className="h-10 flex-1 rounded-none bg-slate-200 dark:bg-slate-800"></div>
            <div className="h-10 w-20 rounded-none bg-slate-200 dark:bg-slate-800"></div>
          </div>
          <div className="divide-y divide-slate-200/70 dark:divide-slate-800/70">
            <div className="py-3">
              <div className="h-4 w-40 rounded-none bg-slate-200 dark:bg-slate-800"></div>
              <div className="mt-2 h-3 w-28 rounded-none bg-slate-200 dark:bg-slate-800"></div>
            </div>
            <div className="py-3">
              <div className="h-4 w-32 rounded-none bg-slate-200 dark:bg-slate-800"></div>
              <div className="mt-2 h-3 w-24 rounded-none bg-slate-200 dark:bg-slate-800"></div>
            </div>
          </div>
        </div>
      ) : (
        <>
          {showHeader && <TaskHeader />}
          {error && (
            <p className="mb-3 border-l-2 border-red-500 px-3 py-2 text-sm text-red-600 dark:text-red-400">
              {error}
            </p>
          )}
          <TaskForm loading={loading} onAdd={add} />
          <TaskList
            items={items}
            onToggle={toggle}
            onRemove={remove}
            onUpdateTask={saveTask}
          />
        </>
      )}
    </div>
  );
}
