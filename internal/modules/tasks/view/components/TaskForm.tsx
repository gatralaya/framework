import { useState } from "react";
import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";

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
      <Button
        type="submit"
        disabled={loading || !title.trim()}
      >
        {loading ? "…" : t("tasks.add")}
      </Button>
    </form>
  );
}
