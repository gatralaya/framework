import { useState, useEffect } from "react";
import { listTasks, createTask, updateTask, deleteTask } from "./api";
import { t } from "../../../modules/index/view/i18n";
import { Card } from "../../../components/card";
import { logout } from "../../auth/view/api";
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
      } catch (err: any) {
        if (!cancelled) setError(err.message || t("tasks.error_load"));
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
      setItems([data.task, ...items]);
    } catch (err: any) {
      setError(err.message || t("tasks.error_create"));
    } finally {
      setLoading(false);
    }
  };

  const toggle = async (item: TaskItem) => {
    setLoading(true);
    try {
      const data = await updateTask(item.id, { done: !item.done });
      setItems(items.map((i) => (i.id === item.id ? data.task : i)));
    } catch (err: any) {
      setError(err.message || t("tasks.error_update"));
    } finally {
      setLoading(false);
    }
  };

  const remove = async (id: string) => {
    setLoading(true);
    try {
      await deleteTask(id);
      setItems(items.filter((i) => i.id !== id));
    } catch (err: any) {
      setError(err.message || t("tasks.error_delete"));
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = async () => {
    await logout();
    window.location.href = "/login";
  };

  return (
    <div className="mx-auto w-full max-w-md">
      <Card>
        {showHeader && <TaskHeader onLogout={handleLogout} />}
        {error && (
          <p className="mb-3 rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
            {error}
          </p>
        )}
        <TaskForm loading={loading} onAdd={add} />
        <TaskList items={items} onToggle={toggle} onRemove={remove} />
      </Card>
    </div>
  );
}
