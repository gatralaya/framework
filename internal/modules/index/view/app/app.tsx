import { useEffect } from "react";
import { t } from "../i18n";
import { AppShell, PageTitle } from "../shell";
import { Card } from "../../../../components/card";
import { menuWithUsername, SiteNav, type MenuItem } from "../../../../components/nav";
import { useCurrentUser, UserMenu } from "../../../../components/user-menu";
import { DashboardManual } from "./DashboardManual";

type User = { id: string; email: string };
export type Initial = { env?: string; path?: string; user?: User | null; menu?: MenuItem[] };

function DashboardSkeleton({ featureCount }: { featureCount: number }) {
  return (
    <div
      role="status"
      aria-label={t("auth.form.loading")}
      aria-busy="true"
      className="flex min-h-full w-full flex-col gap-6"
    >
      <div className="min-h-56 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
      {featureCount > 0 && (
        <div className="grid flex-1 auto-rows-fr grid-cols-2 gap-4 md:grid-cols-2 xl:grid-cols-3">
          {Array.from({ length: featureCount }, (_, index) => (
            <div
              key={index}
              className="min-h-40 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"
            ></div>
          ))}
        </div>
      )}
    </div>
  );
}

// App adalah dashboard di /app. Daftar menu datang dari registry modul (SSR);
// SSR tidak menyertakan sesi, jadi status login dicek saat hidrasi.
export function App({ initial }: { initial: Initial }) {
  const [user, , loading] = useCurrentUser(initial?.user ?? null);

  useEffect(() => {
    if (!user) return;
    if (window.location.pathname === "/app") {
      window.history.replaceState(
        null,
        "",
        `/${user.email}/app${window.location.search}${window.location.hash}`,
      );
    }
  }, [user]);

  const env = initial?.env ?? "development";
  const path = initial?.path ?? "/app";
  const menu = menuWithUsername(initial?.menu, user?.email);
  // Kartu pintasan = fitur selain dashboard/beranda yang sedang dibuka.
  const features = (menu ?? []).filter(
    (item) => item.key !== "dashboard" && item.href !== path,
  );

  return (
    <AppShell
      title={
        <PageTitle>{t("app.menu.dashboard")}</PageTitle>
      }
      nav={<SiteNav items={menu} path={path} />}
      rightPanel={<DashboardManual />}
      mainClassName="px-6 py-8 md:px-8 xl:px-10"
      rightHeader={
        <span className="hidden h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500"></span>
          <span className="truncate">{env}</span>
        </span>
      }
      mobileActions={<UserMenu user={user} loading={loading} />}
    >
      {loading ? (
        <DashboardSkeleton featureCount={features.length} />
      ) : (
        <div className="flex min-h-full w-full flex-col gap-6">
          <Card className="relative flex min-h-56 flex-col justify-end overflow-hidden p-8 md:min-h-64 md:p-10">
            <div
              aria-hidden="true"
              className="pointer-events-none absolute -right-20 -top-24 h-72 w-72 rounded-full bg-gradient-to-br from-sky-400/20 to-indigo-500/10 blur-3xl"
            ></div>
            <div className="relative">
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500">
                {t("app.menu.dashboard")}
              </p>
              <h2 className="mt-3 text-3xl font-semibold tracking-tight md:text-4xl">
                {user
                  ? t("app.dashboard.user", { email: user.email })
                  : t("app.dashboard.guest")}
              </h2>
              <p className="mt-3 max-w-2xl text-base leading-relaxed text-slate-500 dark:text-slate-400">
                {t("app.dashboard.subtitle")}
              </p>
            </div>
          </Card>

          {features.length > 0 && (
            <div className="grid flex-1 auto-rows-fr grid-cols-2 gap-4 md:grid-cols-2 xl:grid-cols-3">
              {features.map((item) => (
                <a
                  key={item.key}
                  href={item.href}
                  className="card group flex min-h-40 flex-col justify-between rounded-none p-6 text-base transition hover:border-sky-300 hover:shadow-md dark:hover:border-sky-800 md:p-8"
                >
                  <span className="font-semibold tracking-tight">{t(item.labelKey)}</span>
                  {item.descKey && (
                    <span className="mt-4 flex items-end justify-between gap-4 text-sm leading-relaxed text-slate-500 dark:text-slate-400">
                      <span>{t(item.descKey)}</span>
                      <span
                        aria-hidden="true"
                        className="shrink-0 text-lg text-slate-400 transition-transform group-hover:translate-x-1 group-hover:text-sky-500"
                      >
                        →
                      </span>
                    </span>
                  )}
                </a>
              ))}
            </div>
          )}
        </div>
      )}
    </AppShell>
  );
}
