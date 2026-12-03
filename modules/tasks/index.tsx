import { useState, useEffect } from "react";
import { listTasks, createTask, updateTask, deleteTask } from "./api";

export function TasksPage() {
  const [items, setItems] = useState<any[]>([]);
  const [title, setTitle] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const data = await listTasks();
        if (!cancelled) setItems(data.tasks || []);
      } catch (err: any) {
        if (!cancelled) setError(err.message || "Gagal memuat tugas");
      }
    })();
    return () => { cancelled = true; };
  }, []);

  const add = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    if (!title.trim()) return;
    setLoading(true);
    try {
      const data = await createTask(title.trim());
      setItems([data.task, ...items]);
      setTitle("");
    } catch (err: any) {
      setError(err.message || "Gagal membuat tugas");
    } finally {
      setLoading(false);
    }
  };

  const toggle = async (item: any) => {
    setLoading(true);
    try {
      const data = await updateTask(item.id, { done: !item.done });
      setItems(items.map((i) => (i.id === item.id ? data.task : i)));
    } catch (err: any) {
      setError(err.message || "Gagal memperbarui tugas");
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
      setError(err.message || "Gagal menghapus tugas");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="max-w-md mx-auto">
      <div className="card">
        <h2 className="text-lg font-bold mb-4">Tugas Saya</h2>
        {error && <p className="text-sm text-red-600 dark:text-red-400 mb-3">{error}</p>}
        <form onSubmit={add} className="flex gap-2 mb-4">
          <input
            className="input flex-1"
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            placeholder="Tambah tugas…"
          />
          <button className="btn btn-primary" disabled={loading || !title.trim()}>
            {loading ? "…" : "Tambah"}
          </button>
        </form>
        <ul className="space-y-2">
          {items.length === 0 && (
            <p className="text-sm text-slate-500 dark:text-slate-400">
              Belum ada tugas.
            </p>
          )}
          {items.map((item) => (
            <li key={item.id} className="flex items-center gap-3 p-2 border rounded-lg bg-white dark:bg-slate-900">
              <input
                type="checkbox"
                checked={item.done}
                onChange={() => toggle(item)}
              />
              <span className={`flex-1 ${item.done ? "line-through text-slate-500" : ""}`}>
                {item.title}
              </span>
              <button
                onClick={() => remove(item.id)}
                className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
              >
                ×
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
