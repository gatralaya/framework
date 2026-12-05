import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";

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
      <p className="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500 dark:border-slate-700 dark:text-slate-400">
        {t("tasks.empty")}
      </p>
    );
  }
  return (
    <ul className="space-y-2">
      {items.map((item) => (
        <li
          key={item.id}
          className="flex items-center gap-3 rounded-xl border border-slate-200 bg-white/70 px-3 py-2.5 transition hover:border-slate-300 dark:border-slate-800 dark:bg-slate-900/60 dark:hover:border-slate-700"
        >
          <input
            type="checkbox"
            checked={item.done}
            onChange={() => onToggle(item)}
            className="h-4 w-4 cursor-pointer accent-sky-500"
          />
          <span
            className={`flex-1 text-sm ${
              item.done
                ? "text-slate-400 line-through"
                : "text-slate-700 dark:text-slate-200"
            }`}
          >
            {item.title}
          </span>
          <Button
            variant="bare"
            onClick={() => onRemove(item.id)}
            aria-label={t("tasks.delete_aria", { title: item.title })}
            className="flex h-7 w-7 items-center justify-center text-slate-400 transition hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-950/40 dark:hover:text-red-400"
          >
            ×
          </Button>
        </li>
      ))}
    </ul>
  );
}
