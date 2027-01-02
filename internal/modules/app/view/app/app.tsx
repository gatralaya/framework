import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ComponentType,
  type ReactNode,
} from "react";
import { IconBrandWhatsapp, IconCoin } from "@tabler/icons-react";
import { getLang, t } from "../i18n";
import { AppShell, PageTitle } from "../shell";
import { Card } from "../../../../components/card";
import { Dropdown } from "../../../../components/dropdown";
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

type WorkspaceHeaderItem = {
  id: string;
  name: string;
  type?: "personal" | "shared";
};

type TokenBalanceState =
  | { status: "loading" }
  | { status: "hidden" }
  | { status: "error" }
  | { status: "loaded"; remaining: number };

function TokenBalanceIndicator({
  user,
  enabled,
}: {
  user: SessionUser | null;
  enabled: boolean;
}) {
  const [state, setState] = useState<TokenBalanceState>({ status: "loading" });

  useEffect(() => {
    if (!enabled || !user?.email) {
      setState({ status: "hidden" });
      return;
    }

    let active = true;
    let denied = false;
    let requestPending = false;
    setState({ status: "loading" });
    const loadBalance = async () => {
      if (!active || denied || requestPending) return;
      requestPending = true;
      try {
        const response = await fetch(`/${user.email}/api/usage`, {
          credentials: "include",
        });
        if (!active) return;
        if (response.status === 401 || response.status === 403) {
          denied = true;
          setState({ status: "hidden" });
          return;
        }
        if (!response.ok) {
          throw new Error(`usage API returned HTTP ${response.status}`);
        }

        const data = (await response.json()) as {
          balance?: { remaining_tokens?: unknown };
        };
        const remaining = data.balance?.remaining_tokens;
        if (
          typeof remaining !== "number" ||
          !Number.isSafeInteger(remaining) ||
          remaining < 0
        ) {
          throw new Error("usage API returned an invalid token balance");
        }
        if (active) setState({ status: "loaded", remaining });
      } catch (error) {
        if (!active) return;
        console.error("Could not load remaining token balance:", error);
        setState({ status: "error" });
      } finally {
        requestPending = false;
      }
    };

    const refreshWhenVisible = () => {
      if (document.visibilityState === "visible") void loadBalance();
    };
    const refreshTimer = window.setInterval(refreshWhenVisible, 15_000);
    window.addEventListener("focus", refreshWhenVisible);
    document.addEventListener("visibilitychange", refreshWhenVisible);
    void loadBalance();
    return () => {
      active = false;
      window.clearInterval(refreshTimer);
      window.removeEventListener("focus", refreshWhenVisible);
      document.removeEventListener("visibilitychange", refreshWhenVisible);
    };
  }, [enabled, user?.email]);

  if (!enabled || !user?.email || state.status === "hidden") return null;

  const commonClassName =
    "inline-flex h-8 shrink-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300";
  if (state.status === "loading") {
    return (
      <span
        role="status"
        aria-label={t("app.tokens.loading")}
        aria-busy="true"
        className={commonClassName}
      >
        <IconCoin aria-hidden="true" className="h-4 w-4 shrink-0" />
        <span
          aria-hidden="true"
          className="h-3 w-10 animate-pulse bg-slate-200 dark:bg-slate-700"
        />
      </span>
    );
  }

  const label =
    state.status === "error"
      ? t("app.tokens.load_failed")
      : `${new Intl.NumberFormat(getLang() === "id" ? "id-ID" : "en-US").format(
          state.remaining,
        )} ${t("usage.remaining")}`;
  return (
    <a
      href={`/${user.email}/usage`}
      aria-label={label}
      title={label}
      className={`${commonClassName} transition hover:border-sky-300 hover:text-sky-700 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:hover:border-sky-700 dark:hover:text-sky-300 ${
        state.status === "error" ? "text-rose-600 dark:text-rose-400" : ""
      }`}
    >
      <IconCoin aria-hidden="true" className="h-4 w-4 shrink-0" />
      {state.status === "error"
        ? "!"
        : new Intl.NumberFormat(getLang() === "id" ? "id-ID" : "en-US").format(
            state.remaining,
          )}
    </a>
  );
}

function WorkspaceHeaderPill({
  user,
  search,
  interactive = false,
  showOnMobile = false,
  onSelect,
}: {
  user: SessionUser | null;
  search: string;
  interactive?: boolean;
  showOnMobile?: boolean;
  onSelect?: (workspaceID: string) => void;
}) {
  const [workspaces, setWorkspaces] = useState<WorkspaceHeaderItem[]>([]);

  useEffect(() => {
    if (!user?.email) {
      setWorkspaces([]);
      return;
    }

    let cancelled = false;
    fetch(`/${user.email}/api/workspaces`, {
      credentials: "include",
    })
      .then(async (response) => {
        if (!response.ok) return { workspaces: [] };
        return response.json();
      })
      .then((data: { workspaces?: WorkspaceHeaderItem[] }) => {
        if (!cancelled) setWorkspaces(data.workspaces ?? []);
      })
      .catch(() => {
        if (!cancelled) setWorkspaces([]);
      });

    return () => {
      cancelled = true;
    };
  }, [user?.email]);

  const workspaceID =
    new URLSearchParams(search).get("workspace") ?? "";
  const active =
    workspaces.find((workspace) => workspace.id === workspaceID) ??
    workspaces.find((workspace) => workspace.type === "personal") ??
    workspaces[0];

  if (!active) return null;

  if (interactive && onSelect) {
    const options = workspaces.map((workspace) => ({
      value: workspace.id,
      label:
        workspace.type === "personal"
          ? t("tasks.workspace.personal")
          : workspace.name,
    }));

    return (
      <div className={showOnMobile ? "min-w-0" : "hidden min-w-0 md:block"}>
        <Dropdown
          id="app-active-workspace"
          ariaLabel={t("tasks.workspace.label")}
          value={active.id}
          options={options}
          onChange={onSelect}
          align="right"
          triggerClassName="h-8 max-w-48 rounded-full bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur dark:bg-slate-900/70 dark:text-slate-300"
          menuClassName="max-w-56"
          renderTrigger={(option) => (
            <span className="inline-flex min-w-0 items-center gap-2">
              <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500" />
              <span className="truncate">{option?.label}</span>
            </span>
          )}
        />
      </div>
    );
  }

  return (
    <span className="hidden h-8 min-w-0 items-center gap-2 rounded-full border border-slate-200 bg-white/70 px-3 text-xs font-medium text-slate-600 backdrop-blur md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-300">
      <span className="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500" />
      <span className="truncate">{active.name}</span>
    </span>
  );
}

export function userFromPrivatePath(pathname: string): string | undefined {
  const match = pathname.match(/^\/(@[^/]+)(?:\/|$)/);
  return match?.[1];
}

export function resolvePrivateRoute(
  pathname: string,
  routes: PrivateRouteRecord[] = privateRoutes,
): PrivateRouteRecord | undefined {
  const cleanPath = pathname.split(/[?#]/, 1)[0] ?? pathname;
  let match: PrivateRouteRecord | undefined;
  for (const route of routes) {
    let matches = false;
    if (route.mount === "root") {
      matches = cleanPath === route.path || cleanPath.startsWith(`${route.path}/`);
    } else {
      const suffix = cleanPath.slice(cleanPath.indexOf("/", 1));
      matches = suffix === route.path || suffix.startsWith(`${route.path}/`);
    }
    if (matches && (!match || route.path.length > match.path.length)) {
      match = route;
    }
  }
  return match;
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
              className="card rounded flex min-h-36 flex-col justify-between p-3 sm:min-h-40 sm:p-6 sm:text-base md:p-8"
            >
              <div className="flex min-w-0 flex-wrap items-center gap-2 sm:gap-4">
                <div className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 sm:h-9 sm:w-9 dark:border-slate-700 dark:bg-slate-900">
                  <div aria-hidden="true" className="h-4 w-4 animate-pulse bg-slate-200 dark:bg-slate-800" />
                </div>
                <div aria-hidden="true" className="h-4 w-3/5 animate-pulse bg-slate-200 dark:bg-slate-800" />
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
  search,
}: {
  initial: Initial;
  route: PrivateRouteRecord;
  pathname: string;
  user: SessionUser | null;
  userLoading: boolean;
  search: string;
}) {
  const menu = useMemo(
    () => menuWithUsername(initial?.menu, user?.email),
    [initial?.menu, user?.email],
  );
  const usageEnabled = menu?.some((item) => item.key === "usage") ?? false;
  const username = userFromPrivatePath(pathname) ?? user?.email;
  const navigate = (href: string) => {
    const target = new URL(href, window.location.href);
    if (route.path === "/tasks" && target.pathname === pathname) {
      const currentParams = new URLSearchParams(search);
      for (const key of ["workspace", "q", "sprint"]) {
        if (target.searchParams.has(key)) continue;
        const value = currentParams.get(key);
        if (value !== null) target.searchParams.set(key, value);
      }
      href = `${target.pathname}${target.search}${target.hash}`;
    }
    window.history.pushState(null, "", href);
    window.dispatchEvent(new PopStateEvent("popstate"));
  };

  const [headerActions, setHeaderActions] = useState<ReactNode>(null);
  const updateHeaderActions = useCallback(
    (actions: ReactNode | null) => setHeaderActions(actions),
    [],
  );

  const props: PrivatePageProps = {
    username,
    user,
    userLoading,
    pathname,
    search: typeof window === "undefined" ? "" : window.location.search,
    hash: typeof window === "undefined" ? "" : window.location.hash,
    navigate,
    setHeaderActions: updateHeaderActions,
  };

  const Page = route.load ? privatePageComponent(route.load) : undefined;
  const [pageReadyPath, setPageReadyPath] = useState<string | null>(null);
  const markPageReady = useCallback(() => setPageReadyPath(route.path), [route.path]);
  const Panel =
    route.loadPanel && pageReadyPath === route.path
      ? privatePanelComponent(route.loadPanel)
      : undefined;
  const PageFallback = route.loadingFallback;

  useEffect(() => {
    if (
      route.path !== "/tasks" &&
      route.path !== "/sprints/burndown" &&
      route.path !== "/insights/sprints/burndown"
    ) {
      setHeaderActions(null);
    }
  }, [route.path]);

  return (
    <AppShell
      title={<PageTitle>{route.menuKey ? t(`app.menu.${route.menuKey}`) : route.path}</PageTitle>}
      nav={
        <SiteNav
          items={menu}
          path={`${pathname}${search}`}
          username={username}
          accountUsername={user?.username}
          accountPhone={user?.phone}
          displayName={user?.display_name}
          onNavigate={navigate}
        />
      }
      rightHeader={
        <>
          {headerActions}
          <WorkspaceHeaderPill
            user={user}
            search={search}
            showOnMobile={route.path === "/tasks" || route.path.startsWith("/sprints") || route.path.startsWith("/insights") || route.path === "/messages" || route.path === "/feed" || route.path === "/app" || route.path === "/workspaces"}
            interactive={
              route.path === "/tasks" ||
              route.path === "/sprints" ||
              route.path === "/sprints/plan" ||
              route.path === "/insights" ||
              route.path === "/sprints/velocity" ||
              route.path === "/sprints/burndown" ||
              route.path === "/sprints/completion"
              || route.path === "/insights/velocity"
              || route.path === "/insights/sprints/burndown"
              ||               route.path === "/insights/sprint-completion"
              || route.path === "/messages"
              || route.path === "/feed"
              || route.path === "/app"
              || route.path === "/workspaces"
            }
            onSelect={(workspaceID) => {
              const params = new URLSearchParams(window.location.search);
              params.set("workspace", workspaceID);
              if (route.path === "/sprints/burndown") {
                params.delete("sprint");
              }
              navigate(
                `${window.location.pathname}?${params.toString()}${window.location.hash}`,
              );
            }}
          />
        </>
      }
      mobileActions={
        <div className="flex items-center gap-2">
          <TokenBalanceIndicator user={user} enabled={usageEnabled} />
          <UserMenu user={user} loading={userLoading} />
        </div>
      }
      showHeaderPreferencesControls={false}
      showControlPanelPreferencesControls={false}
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
  const [search, setSearch] = useState(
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

  const menu = useMemo(
    () => menuWithUsername(initial?.menu, user?.email),
    [initial?.menu, user?.email],
  );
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
        search={search}
      />
    );
  }

  const path = pathname ? `${pathname}${search}` : (initial?.path ?? "/app");
  const usageEnabled = menu?.some((item) => item.key === "usage") ?? false;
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

  const whatsappCard = (
    <button
      key="whatsapp-connect"
      type="button"
      onClick={() =>
        window.dispatchEvent(
          new CustomEvent("gatra:open-settings", {
            detail: { tab: "whatsapp" },
          }),
        )
      }
      className="card group flex min-h-36 flex-col justify-between rounded p-3 text-left text-sm transition hover:border-sky-300 hover:shadow-md sm:min-h-40 sm:p-6 sm:text-base dark:hover:border-sky-800 md:p-8"
    >
      <div className="flex min-w-0 flex-wrap items-center gap-2 sm:gap-4">
        <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 text-slate-500 transition-colors sm:h-9 sm:w-9 group-hover:border-sky-200 group-hover:bg-sky-50 group-hover:text-sky-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:group-hover:border-sky-800 dark:group-hover:bg-sky-950 dark:group-hover:text-sky-400">
          <IconBrandWhatsapp className="h-5 w-5" />
        </span>
        <span className="min-w-0 break-words font-semibold tracking-tight">
          Koneksi WhatsApp
        </span>
      </div>
      <span className="mt-4 flex items-end justify-between gap-4 text-sm leading-relaxed text-slate-500 dark:text-slate-400">
        <span>Kelola perangkat WhatsApp Anda.</span>
      </span>
    </button>
  );

  return (
    <AppShell
      title={
        <PageTitle>{t("app.menu.dashboard")}</PageTitle>
      }
      nav={<SiteNav items={menu} path={path} username={user?.email} accountUsername={user?.username} accountPhone={user?.phone} displayName={user?.display_name} />}
      rightPanel={<DashboardManual />}
      mainClassName="px-3 py-3 sm:px-6 sm:py-6 md:px-8 md:py-8 xl:px-10 xl:py-10"
      rightHeader={
        <WorkspaceHeaderPill
          user={user}
          search={search}
          interactive
          showOnMobile
          onSelect={(workspaceID) => {
            const params = new URLSearchParams(window.location.search);
            params.set("workspace", workspaceID);
            const href = `${window.location.pathname}?${params.toString()}${window.location.hash}`;
            window.history.pushState(null, "", href);
            window.dispatchEvent(new PopStateEvent("popstate"));
          }}
        />
      }
      mobileActions={
        <div className="flex items-center gap-2">
          <TokenBalanceIndicator user={user} enabled={usageEnabled} />
          <UserMenu user={user} loading={loading} />
        </div>
      }
      showHeaderPreferencesControls={false}
      showControlPanelPreferencesControls={false}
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
                  ? t("app.dashboard.user", {
                      email: user.display_name || user.email,
                    })
                  : t("app.dashboard.guest")}
              </h2>
              <p className="mt-2 max-w-2xl text-sm leading-relaxed text-slate-500 sm:mt-3 sm:text-base dark:text-slate-400">
                {t("app.dashboard.subtitle")}
              </p>
            </div>
          </Card>

          {shortcutFeatures.length > 0 && (
            <div className="grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3">
              {(() => {
                const nodes = [];
                let inserted = false;
                for (const item of shortcutFeatures) {
                  if (!inserted && item.key === "feed") {
                    nodes.push(whatsappCard);
                    inserted = true;
                  }
                  nodes.push(
                    <a
                      key={item.key}
                      href={item.href}
                      className="card group flex min-h-36 flex-col justify-between rounded p-3 text-sm transition hover:border-sky-300 hover:shadow-md sm:min-h-40 sm:p-6 sm:text-base dark:hover:border-sky-800 md:p-8"
                    >
                      <div className="flex min-w-0 flex-wrap items-center gap-2 sm:gap-4">
                        <span className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-slate-50 text-slate-500 transition-colors sm:h-9 sm:w-9 group-hover:border-sky-200 group-hover:bg-sky-50 group-hover:text-sky-600 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-400 dark:group-hover:border-sky-800 dark:group-hover:bg-sky-950 dark:group-hover:text-sky-400">
                          <FeatureIcon feature={item.key} />
                        </span>
                        <span className="min-w-0 break-words font-semibold tracking-tight">
                          {t(item.labelKey)}
                        </span>
                      </div>
                      {item.descKey && (
                        <span className="mt-4 flex items-end justify-between gap-4 text-sm leading-relaxed text-slate-500 dark:text-slate-400">
                          <span>{t(item.descKey)}</span>
                        </span>
                      )}
                    </a>,
                  );
                }
                if (!inserted) nodes.push(whatsappCard);
                return nodes;
              })()}
            </div>
          )}
          {shortcutFeatures.length === 0 && (
            <div className="grid flex-1 auto-rows-fr grid-cols-2 gap-2 sm:gap-4 md:grid-cols-2 xl:grid-cols-3">
              {whatsappCard}
            </div>
          )}
        </div>
      )}
    </AppShell>
  );
}
