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
    </div>
  );
}
