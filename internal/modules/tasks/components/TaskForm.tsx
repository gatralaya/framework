import { useState } from "react";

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
        placeholder="Tambah tugas…"
        aria-label="Judul tugas baru"
      />
      <button
        className="btn btn-primary"
        disabled={loading || !title.trim()}
      >
        {loading ? "…" : "Tambah"}
      </button>
    </form>
  );
}
