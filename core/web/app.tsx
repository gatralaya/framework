import { useState } from "react";
import { AuthPage } from "../../modules/auth/components/App";
import { TasksPage } from "../../modules/tasks/components/App";

export function App({ initial }: { initial: any }) {
  const [tab, setTab] = useState<"auth" | "tasks">("auth");

  return (
    <div className="space-y-4 p-6">
      <div className="flex items-center gap-2">
        <h1 className="text-2xl font-bold">Gatra Framework</h1>
        <span className="text-xs font-medium px-2 py-1 rounded-full border">
          {initial.env ?? "development"}
        </span>
      </div>
      <div className="flex gap-2">
        <button
          onClick={() => setTab("auth")}
          className={`px-4 py-1 rounded-md text-sm font-medium transition ${
            tab === "auth"
              ? "bg-slate-900 text-white dark:bg-slate-800"
              : "text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
          }`}
        >
          Autentikasi
        </button>
        <button
          onClick={() => setTab("tasks")}
          className={`px-4 py-1 rounded-md text-sm font-medium transition ${
            tab === "tasks"
              ? "bg-slate-900 text-white dark:bg-slate-800"
              : "text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800"
          }`}
          disabled={!initial.user}
        >
          Tugas
        </button>
      </div>
      {tab === "auth" ? <AuthPage /> : <TasksPage />}
    </div>
  );
}
