import { useEffect } from "react";
import { t } from "../i18n";
import { AppShell, PageTitle } from "../shell";
import { Card } from "../../../../components/card";
import { menuIcon, menuWithUsername, SiteNav, type MenuItem } from "../../../../components/nav";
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

function FeatureIcon({ feature }: { feature: string }) {
  const Icon = menuIcon(feature);
  return <Icon aria-hidden="true" className="h-5 w-5" />;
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
  const shortcutFeatures = features.flatMap((item) => {
    if (item.visibilityEndpoint) return [];
    if (item.key !== "tasks") return [item];
    const backlogHref =
      item.href.split("?")[0] + "?view=backlog";
    return [
      item,
      {
        key: "tasks-backlog",
        href: backlogHref,
        labelKey: "tasks.view.backlog",
        descKey: "app.dashboard.backlog_desc",
      },
    ];
  });
  const backlogFeatureIndex = shortcutFeatures.findIndex(
    (item) => item.key === "tasks-backlog",
  );
  const workspaceFeatureIndex = shortcutFeatures.findIndex(
    (item) => item.key === "workspaces",
  );
  if (
    backlogFeatureIndex >= 0 &&
    workspaceFeatureIndex >= 0 &&
    backlogFeatureIndex > workspaceFeatureIndex
  ) {
    const [backlogFeature] = shortcutFeatures.splice(backlogFeatureIndex, 1);
    if (backlogFeature) {
      shortcutFeatures.splice(workspaceFeatureIndex, 0, backlogFeature);
    }
  }

  return (
    <AppShell
      title={
        <PageTitle>{t("app.menu.dashboard")}</PageTitle>
      }
      nav={<SiteNav items={menu} path={path} username={user?.email} />}
      rightPanel={<DashboardManual />}
      mainClassName="px-3 py-4 sm:px-6 sm:py-6 md:px-8 md:py-8 xl:px-10"
      rightHeader={
        <span className="hidden h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500"></span>
          <span className="truncate">{env}</span>
        </span>
      }
      mobileActions={<UserMenu user={user} loading={loading} />}
    >
      {loading ? (
        <DashboardSkeleton featureCount={shortcutFeatures.length} />
      ) : (
        <div className="flex min-h-full w-full flex-col gap-6">
          <Card className="relative flex min-h-48 flex-col justify-end overflow-hidden p-5 sm:min-h-56 sm:p-8 md:min-h-64 md:p-10">
            <div
              aria-hidden="true"
              className="pointer-events-none absolute -right-20 -top-24 h-72 w-72 rounded-full bg-gradient-to-br from-sky-400/20 to-indigo-500/10 blur-3xl"
            ></div>
            <div className="relative">
              <p className="text-xs font-semibold uppercase tracking-[0.18em] text-slate-400 dark:text-slate-500">
                {t("app.menu.dashboard")}
              </p>
              <h2 className="mt-2 text-xl font-semibold tracking-tight sm:mt-3 sm:text-3xl md:text-4xl">
                {user
                  ? t("app.dashboard.user", { email: user.email })
                  : t("app.dashboard.guest")}
              </h2>
              <p className="mt-2 max-w-2xl text-sm leading-relaxed text-slate-500 sm:mt-3 sm:text-base dark:text-slate-400">
                {t("app.dashboard.subtitle")}
              </p>
            </div>
          </Card>

          {shortcutFeatures.length > 0 && (
            <div className="grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3">
              {shortcutFeatures.map((item) => (
                <a
                  key={item.key}
                  href={item.href}
                  className="card group flex min-h-36 flex-col justify-between rounded-none p-3 text-sm transition hover:border-sky-300 hover:shadow-md sm:min-h-40 sm:p-6 sm:text-base dark:hover:border-sky-800 md:p-8"
                >
                  <div className="flex min-w-0 items-start justify-between gap-2 sm:gap-4">
                    <span className="font-semibold tracking-tight">{t(item.labelKey)}</span>
                    <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 text-slate-500 transition-colors sm:h-9 sm:w-9 group-hover:border-sky-200 group-hover:bg-sky-50 group-hover:text-sky-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:group-hover:border-sky-800 dark:group-hover:bg-sky-950 dark:group-hover:text-sky-400">
                      <FeatureIcon feature={item.key} />
                    </span>
                  </div>
                  {item.descKey && (
                    <span className="mt-4 flex items-end justify-between gap-4 text-sm leading-relaxed text-slate-500 dark:text-slate-400">
                      <span>{t(item.descKey)}</span>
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
