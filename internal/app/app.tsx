import { useEffect, useState } from "react";
import { t } from "./i18n";
import { AppShell } from "./shell";
import { Avatar } from "../components/avatar";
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
  const [menuOpen, setMenuOpen] = useState(false);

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
          <div className="relative">
            <Avatar
              email={user.email}
              aria-haspopup="menu"
              aria-expanded={menuOpen}
              onClick={() => setMenuOpen((o) => !o)}
            />
            {menuOpen && (
              <>
                <div
                  className="fixed inset-0 z-10 cursor-default"
                  onClick={() => setMenuOpen(false)}
                />
                <div
                  role="menu"
                  className="absolute right-0 z-20 mt-2 w-48 overflow-hidden rounded-none border border-slate-200 bg-white/95 shadow-lg backdrop-blur dark:border-slate-700 dark:bg-slate-900/95"
                >
                  <p className="truncate border-b border-slate-100 px-3 py-2 text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400">
                    {user.email}
                  </p>
                  <button
                    type="button"
                    role="menuitem"
                    onClick={handleLogout}
                    className="block w-full px-3 py-2 text-left text-xs font-medium text-slate-700 transition hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
                  >
                    {t("auth.card.logout")}
                  </button>
                </div>
              </>
            )}
          </div>
        ) : undefined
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
