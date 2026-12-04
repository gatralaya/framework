import { useEffect, useState } from "react";
import { t } from "./i18n";
import { PageShell } from "./shell";
import { Button } from "../components/button";
import { AuthPage } from "../modules/auth/view/App";
import { me } from "../modules/auth/view/api";
import { TasksPage } from "../modules/tasks/view/App";

const TABS = [
  { key: "auth", labelKey: "app.tab_auth" },
  { key: "tasks", labelKey: "app.tab_tasks" },
] as const;

export function App({ initial }: { initial: any }) {
  const [tab, setTab] = useState<"auth" | "tasks">("auth");
  const [user, setUser] = useState<any>(initial?.user ?? null);

  // SSR tidak menyertakan sesi, jadi status login dicek saat hidrasi. Tab
  // Tugas baru aktif setelah /auth/me memastikan pengguna benar-benar login.
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const u = (await me())?.user ?? null;
        if (!cancelled) setUser(u);
      } catch {
        // jaringan gagal: tetap anggap tamu, tab Tugas nonaktif
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <PageShell
      right={
        <span className="flex items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 py-1 text-xs font-medium text-slate-600 backdrop-blur dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
          <span className="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
          {initial.env ?? "development"}
        </span>
      }
    >
      <div className="text-center">
        <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">
          {t("app.heading_prefix")} <span className="gradient-text">Gatra</span>
        </h1>
        <p className="mt-3 text-slate-600 dark:text-slate-400">
          {t("app.subtitle")}
        </p>
      </div>

      <div className="mt-8 flex justify-center">
        <div className="flex items-center gap-1 rounded-none border border-slate-200 bg-white/70 p-1 backdrop-blur dark:border-slate-700 dark:bg-slate-900/70">
          {TABS.map((tabItem) => (
            <Button
              key={tabItem.key}
              variant="bare"
              onClick={() => setTab(tabItem.key)}
              disabled={tabItem.key === "tasks" && !user}
              className={`px-5 py-2 text-sm font-medium transition ${
                tab === tabItem.key
                  ? "bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25"
                  : "text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
              } disabled:cursor-not-allowed disabled:opacity-50`}
            >
              {t(tabItem.labelKey)}
            </Button>
          ))}
        </div>
      </div>

      <div className="mt-10">
        {tab === "auth" ? <AuthPage onUserChange={setUser} /> : <TasksPage />}
      </div>
    </PageShell>
  );
}
