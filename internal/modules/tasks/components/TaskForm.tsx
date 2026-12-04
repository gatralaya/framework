import { useState } from "react";
import { t } from "../../../app/i18n";

type Props = {
  loading: boolean;
  onAdd: (title: string) => void;
};

export function TaskForm({ loading, onAdd }: Props) {
  const [title, setTitle] = useState("");

  const submit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) return;
    onAdd(title.trim());
    setTitle("");
  };

  return (
    <form onSubmit={submit} className="mb-5 flex gap-2">
      <input
        className="input flex-1"
        value={title}
        onChange={(e) => setTitle(e.target.value)}
        placeholder={t("tasks.add_ph")}
        aria-label={t("tasks.add_aria")}
      />
      <button
        className="btn btn-primary"
        disabled={loading || !title.trim()}
      >
        {loading ? "…" : t("tasks.add")}
      </button>
    </form>
  );
}
