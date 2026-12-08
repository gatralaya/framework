import { useEffect } from "react";
import { t } from "../i18n";
import { AppShell, PageTitle } from "../shell";
import { Card } from "../../../../components/card";
import { SiteNav, type MenuItem } from "../../../../components/nav";
import { useCurrentUser, UserMenu } from "../../../../components/user-menu";

type User = { id: string; email: string };
export type Initial = { env?: string; path?: string; user?: User | null; menu?: MenuItem[] };

function DashboardSkeleton({ featureCount }: { featureCount: number }) {
  return (
    <div
      role="status"
      aria-label={t("auth.form.loading")}
      aria-busy="true"
      className="mx-auto w-full max-w-md"
    >
      <div className="h-40 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"></div>
      {Array.from({ length: featureCount }, (_, index) => (
        <div
          key={index}
          className="mt-3 h-14 w-full animate-pulse rounded-none bg-slate-200 dark:bg-slate-800"
        ></div>
      ))}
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
  const menu = initial?.menu;
  // Kartu pintasan = fitur selain dashboard/beranda yang sedang dibuka.
  const features = (menu ?? []).filter(
    (item) => item.key !== "dashboard" && item.href !== path,
  );

  return (
    <AppShell
      title={
        <PageTitle>{t("app.menu.dashboard")}</PageTitle>
      }
      nav={<SiteNav items={menu} path={path} username={user?.email} />}
      rightHeader={
        <span className="inline-flex h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500"></span>
          <span className="truncate">{env}</span>
        </span>
      }
      mobileActions={<UserMenu user={user} loading={loading} />}
    >
        {loading ? (
          <DashboardSkeleton featureCount={features.length} />
        ) : (
          <div className="mx-auto w-full max-w-md">
            <Card className="h-40">
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500">
                {t("app.menu.dashboard")}
              </p>
              <h2 className="mt-1 text-lg font-semibold tracking-tight">
                {user
                  ? t("app.dashboard.user", { email: user.email })
                  : t("app.dashboard.guest")}
              </h2>
              <p className="mt-2 text-sm text-slate-500 dark:text-slate-400">
                {t("app.dashboard.subtitle")}
              </p>
            </Card>

            {features.length > 0 && (
              <div className="mt-3 grid gap-3">
                {features.map((item) => (
                  <a
                    key={item.key}
                    href={item.href}
                    className="card flex h-14 items-center justify-between rounded-none px-5 text-sm transition hover:shadow-md"
                  >
                    <span>
                      <span className="font-medium">{t(item.labelKey)}</span>
                      {item.descKey && (
                        <span className="ml-2 text-slate-500 dark:text-slate-400">
                          {t(item.descKey)}
                        </span>
                      )}
                    </span>
                    <span aria-hidden="true" className="text-slate-400">→</span>
                  </a>
                ))}
              </div>
            )}
          </div>
        )}
    </AppShell>
  );
}
