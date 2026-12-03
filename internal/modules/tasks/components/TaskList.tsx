export type TaskItem = {
  id: string;
  title: string;
  done: boolean;
};

type Props = {
  items: TaskItem[];
  onToggle: (item: TaskItem) => void;
  onRemove: (id: string) => void;
};

export function TaskList({ items, onToggle, onRemove }: Props) {
  if (items.length === 0) {
    return (
      <p className="text-sm text-slate-500 dark:text-slate-400">Belum ada tugas.</p>
    );
  }
  return (
    <ul className="space-y-2">
      {items.map((item) => (
        <li
          key={item.id}
          className="flex items-center gap-3 p-2 border rounded-lg bg-white dark:bg-slate-900"
        >
          <input
            type="checkbox"
            checked={item.done}
            onChange={() => onToggle(item)}
          />
          <span className={`flex-1 ${item.done ? "line-through text-slate-500" : ""}`}>
            {item.title}
          </span>
          <button
            onClick={() => onRemove(item.id)}
            className="text-slate-400 hover:text-red-600 dark:hover:text-red-400"
          >
            ×
          </button>
        </li>
      ))}
    </ul>
  );
}
