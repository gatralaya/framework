import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useState,
  type ComponentType,
  type ReactNode,
} from "react";
import { t } from "../i18n";
import { AppShell, PageTitle } from "../shell";
import { Card } from "../../../../components/card";
import { menuIcon, menuWithUsername, SiteNav, type MenuItem } from "../../../../components/nav";
import {
  useCurrentUser,
  UserMenu,
  type SessionUser,
} from "../../../../components/user-menu";
import { DashboardManual } from "./DashboardManual";
import { privateRoutes } from "../private-registry.generated";
import type { PrivatePageProps, PrivateRouteRecord } from "../../../../components/private-app/contract";

export type Initial = {
  env?: string;
  path?: string;
  user?: SessionUser | null;
  menu?: MenuItem[];
};

export function userFromPrivatePath(pathname: string): string | undefined {
  const match = pathname.match(/^\/(@[^/]+)(?:\/|$)/);
  return match?.[1];
}

export function resolvePrivateRoute(
  pathname: string,
  routes: PrivateRouteRecord[] = privateRoutes,
): PrivateRouteRecord | undefined {
  const cleanPath = pathname.split(/[?#]/, 1)[0] ?? pathname;
  for (const route of routes) {
    if (route.mount === "root") {
      if (cleanPath === route.path || cleanPath.startsWith(`${route.path}/`)) return route;
      continue;
    }
    const suffix = cleanPath.slice(cleanPath.indexOf("/", 1));
    if (suffix === route.path || suffix.startsWith(`${route.path}/`)) return route;
  }
  return undefined;
}

const privatePageComponents = new WeakMap<
  NonNullable<PrivateRouteRecord["load"]>,
  ComponentType<PrivatePageProps>
>();
const privatePanelComponents = new WeakMap<
  NonNullable<PrivateRouteRecord["loadPanel"]>,
  ComponentType
>();

function privatePageComponent(
  load: NonNullable<PrivateRouteRecord["load"]>,
): ComponentType<PrivatePageProps> {
  let Page = privatePageComponents.get(load);
  if (!Page) {
    Page = lazy(load);
    privatePageComponents.set(load, Page);
  }
  return Page;
}

function privatePanelComponent(
  load: NonNullable<PrivateRouteRecord["loadPanel"]>,
): ComponentType {
  let Panel = privatePanelComponents.get(load);
  if (!Panel) {
    Panel = lazy(load);
    privatePanelComponents.set(load, Panel);
  }
  return Panel;
}

function RouterSkeleton({ children }: { children?: ReactNode }) {
  return (
    <div
      role="status"
      aria-label={t("auth.form.loading")}
      aria-busy="true"
      className="w-full"
    >
      {children ?? (
        <div aria-hidden="true" className="max-w-3xl space-y-4">
          <div className="h-5 w-1/3 animate-pulse bg-slate-200 dark:bg-slate-800" />
          <div className="space-y-3">
            {[0, 1, 2, 3].map((line) => (
              <div
                key={line}
                className={`h-3 animate-pulse bg-slate-200 dark:bg-slate-800 ${
                  line === 3 ? "w-2/3" : "w-full"
                }`}
              />
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function DashboardSkeleton({ features }: { features: MenuItem[] }) {
  return (
    <div
      data-dashboard-skeleton
      role="status"
      aria-label={t("auth.form.loading")}
      aria-busy="true"
      className="flex min-h-full w-full flex-col gap-6"
    >
      <Card
        data-dashboard-skeleton-hero
        className="relative flex min-h-48 flex-col justify-end overflow-hidden p-5 sm:min-h-56 sm:p-8 md:min-h-64 md:p-10"
      >
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -right-20 -top-24 h-72 w-72 rounded-full bg-gradient-to-br from-sky-400/20 to-indigo-500/10 blur-3xl dark:from-emerald-400/20 dark:to-green-500/10"
        />
        <div className="relative w-full">
          <div aria-hidden="true" className="h-3 w-24 animate-pulse bg-slate-200 dark:bg-slate-800" />
          <div aria-hidden="true" className="mt-4 h-7 w-3/5 animate-pulse bg-slate-200 dark:bg-slate-800 sm:mt-5 sm:h-9 md:h-11" />
          <div aria-hidden="true" className="mt-3 h-4 w-full max-w-2xl animate-pulse bg-slate-200 dark:bg-slate-800" />
          <div aria-hidden="true" className="mt-2 h-4 w-4/5 max-w-xl animate-pulse bg-slate-200 dark:bg-slate-800" />
        </div>
      </Card>
      {features.length > 0 && (
        <div className="grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3">
          {features.map((feature) => (
            <div
              key={feature.key}
              data-dashboard-skeleton-card
              className="card flex min-h-36 flex-col justify-between rounded-none p-3 sm:min-h-40 sm:p-6 sm:text-base md:p-8"
            >
              <div className="flex min-w-0 items-start justify-between gap-2 sm:gap-4">
                <div aria-hidden="true" className="h-4 w-3/5 animate-pulse bg-slate-200 dark:bg-slate-800" />
                <div className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 sm:h-9 sm:w-9 dark:border-slate-700 dark:bg-slate-900">
                  <div aria-hidden="true" className="h-4 w-4 animate-pulse bg-slate-200 dark:bg-slate-800" />
                </div>
              </div>
              {feature.descKey && (
                <div aria-hidden="true" className="mt-4 space-y-2">
                  <div className="h-3 w-full animate-pulse bg-slate-200 dark:bg-slate-800" />
                  <div className="h-3 w-4/5 animate-pulse bg-slate-200 dark:bg-slate-800" />
                </div>
              )}
            </div>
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

function PrivatePageMount({
  Page,
  props,
  onMount,
}: {
  Page: ComponentType<PrivatePageProps>;
  props: PrivatePageProps;
  onMount: () => void;
}) {
  useEffect(onMount, [onMount]);
  return <Page {...props} />;
}

function PrivateRoute({
  initial,
  route,
  pathname,
  user,
  userLoading,
}: {
  initial: Initial;
  route: PrivateRouteRecord;
  pathname: string;
  user: SessionUser | null;
  userLoading: boolean;
}) {
  const menu = menuWithUsername(initial?.menu, user?.email);
  const username = userFromPrivatePath(pathname) ?? user?.email;
  const navigate = (href: string) => {
    window.history.pushState(null, "", href);
    window.dispatchEvent(new PopStateEvent("popstate"));
  };

  const props: PrivatePageProps = {
    username,
    user,
    userLoading,
    pathname,
    search: typeof window === "undefined" ? "" : window.location.search,
    hash: typeof window === "undefined" ? "" : window.location.hash,
    navigate,
  };

  const Page = route.load ? privatePageComponent(route.load) : undefined;
  const [pageReadyPath, setPageReadyPath] = useState<string | null>(null);
  const markPageReady = useCallback(() => setPageReadyPath(route.path), [route.path]);
  const Panel =
    route.loadPanel && pageReadyPath === route.path
      ? privatePanelComponent(route.loadPanel)
      : undefined;
  const PageFallback = route.loadingFallback;

  return (
    <AppShell
      title={<PageTitle>{route.menuKey ? t(`app.menu.${route.menuKey}`) : route.path}</PageTitle>}
      nav={<SiteNav items={menu} path={pathname} username={username} onNavigate={navigate} />}
      rightHeader={
        <span className="hidden h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
          <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500" />
          <span className="truncate">{initial.env ?? "development"}</span>
        </span>
      }
      mobileActions={<UserMenu user={user} loading={userLoading} />}
      rightPanel={
        Panel ? (
          <Suspense fallback={<RouterSkeleton />}>
            <Panel />
          </Suspense>
        ) : undefined
      }
    >
      {Page ? (
        <Suspense
          fallback={
            <RouterSkeleton>
              {PageFallback ? <PageFallback {...props} /> : undefined}
            </RouterSkeleton>
          }
        >
          <PrivatePageMount Page={Page} props={props} onMount={markPageReady} />
        </Suspense>
      ) : (
        <RouterSkeleton />
      )}
    </AppShell>
  );
}

// App adalah dashboard di /app. Daftar menu datang dari registry modul (SSR);
// SSR tidak menyertakan sesi, jadi status login dicek saat hidrasi.
export function App({ initial }: { initial: Initial }) {
  const [pathname, setPathname] = useState(
    () => (typeof window !== "undefined" ? window.location.pathname : initial?.path ?? "/app"),
  );
  const [, setSearch] = useState(
    () => (typeof window !== "undefined" ? window.location.search : ""),
  );
  const [, setHash] = useState(
    () => (typeof window !== "undefined" ? window.location.hash : ""),
  );

  useEffect(() => {
    const syncLocation = () => {
      setPathname(window.location.pathname);
      setSearch(window.location.search);
      setHash(window.location.hash);
    };
    window.addEventListener("popstate", syncLocation);
    window.addEventListener("hashchange", syncLocation);
    return () => {
      window.removeEventListener("popstate", syncLocation);
      window.removeEventListener("hashchange", syncLocation);
    };
  }, []);

  useEffect(() => {
    const onClick = (event: MouseEvent) => {
      if (event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
      const target = (event.target as HTMLElement | null)?.closest("a");
      if (!target) return;
      const href = target.getAttribute("href");
      if (!href || href.startsWith("#")) return;
      const url = new URL(href, window.location.origin);
      if (url.origin !== window.location.origin) return;
      const route = resolvePrivateRoute(url.pathname);
      if (!route) return;
      event.preventDefault();
      navigate(url.pathname + url.search + url.hash);
    };
    const navigate = (href: string) => {
      window.history.pushState(null, "", href);
      setPathname(window.location.pathname);
      setSearch(window.location.search);
      setHash(window.location.hash);
    };
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, []);

  const [user, , loading] = useCurrentUser(initial?.user ?? null);

  useEffect(() => {
    if (!user) return;
    if (window.location.pathname === "/app") {
      window.history.replaceState(
        null,
        "",
        `/${user.email}/app${window.location.search}${window.location.hash}`,
      );
      setPathname(`/${user.email}/app`);
    }
  }, [user]);

  const route = resolvePrivateRoute(pathname);
  const isDashboardRoute =
    route?.path === "/app" &&
    (pathname === "/app" || /^\/[^/]+\/app$/.test(pathname));
  useEffect(() => {
    if (!loading && !user && route && !isDashboardRoute) {
      window.location.replace("/login");
    }
  }, [loading, user, route, isDashboardRoute]);
  if (route && !isDashboardRoute) {
    return (
      <PrivateRoute
        initial={initial}
        route={route}
        pathname={pathname}
        user={user}
        userLoading={loading}
      />
    );
  }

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
        <DashboardSkeleton features={shortcutFeatures} />
      ) : (
        <div className="flex min-h-full w-full flex-col gap-6">
          <Card className="relative flex min-h-48 flex-col justify-end overflow-hidden p-5 sm:min-h-56 sm:p-8 md:min-h-64 md:p-10">
            <div
              aria-hidden="true"
              className="pointer-events-none absolute -right-20 -top-24 h-72 w-72 rounded-full bg-gradient-to-br from-sky-400/20 to-indigo-500/10 blur-3xl dark:from-emerald-400/20 dark:to-green-500/10"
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
