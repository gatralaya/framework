import { useEffect, useState } from "react";
import { t } from "./i18n";
import { AppShell } from "./shell";
import { Button } from "../components/button";
import { AuthPage } from "../modules/auth/view/App";
import { logout, me } from "../modules/auth/view/api";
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

  const active = TABS.find((item) => item.key === tab) ?? TABS[0];
  const env = initial?.env ?? "development";

  const handleLogout = async () => {
    await logout();
    window.location.href = "/login";
  };

  return (
    <AppShell
      title={
        <div className="flex min-w-0 items-baseline gap-2">
          <span className="shrink-0 text-xs font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500">
            {t("app.heading_prefix")}
          </span>
          <h1 className="truncate text-base font-semibold tracking-tight">
            {t(active.labelKey)}
          </h1>
        </div>
      }
      nav={TABS.map((tabItem) => (
        <Button
          key={tabItem.key}
          variant="bare"
          onClick={() => setTab(tabItem.key)}
          disabled={tabItem.key === "tasks" && !user}
          className={`shrink-0 whitespace-nowrap px-4 py-2 text-sm font-medium transition md:w-full md:text-left ${
            tab === tabItem.key
              ? "bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25"
              : "text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
          } disabled:cursor-not-allowed disabled:opacity-50`}
        >
          {t(tabItem.labelKey)}
        </Button>
      ))}
      rightHeader={
        <span className="flex min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 py-1 text-xs font-medium text-slate-600 backdrop-blur dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500"></span>
          <span className="truncate">{env}</span>
        </span>
      }
      mobileActions={
        user ? (
          <Button
            variant="secondary"
            onClick={handleLogout}
            className="px-3 py-1.5 text-xs"
          >
            {t("auth.card.logout")}
          </Button>
        ) : undefined
      }
      right={
        user ? (
          <div className="space-y-4">
            <div className="flex items-center gap-3">
              <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-indigo-600 text-base font-bold text-white shadow-lg shadow-indigo-500/25">
                {String(user.email).charAt(0).toUpperCase()}
              </span>
              <div className="min-w-0">
                <p className="text-[11px] font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500">
                  {t("auth.card.account_title")}
                </p>
                <p className="truncate text-sm font-medium text-slate-900 dark:text-slate-100">
                  {user.email}
                </p>
              </div>
            </div>
            <Button
              variant="secondary"
              onClick={handleLogout}
              className="w-full justify-center px-3 py-2 text-sm"
            >
              {t("auth.card.logout")}
            </Button>
          </div>
        ) : (
          <p className="text-sm text-slate-500 dark:text-slate-400">
            {t("auth.card.login_sub")}
          </p>
        )
      }
    >
      {tab === "auth" ? (
        <AuthPage showLogout={false} onUserChange={setUser} />
      ) : (
        <TasksPage showHeader={false} />
      )}
    </AppShell>
  );
}
