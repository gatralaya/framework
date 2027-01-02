import {
  useEffect,
  useId,
  useMemo,
  useState,
  type ComponentType,
  type MouseEvent,
  type ReactNode,
} from "react";
import {
  IconArchive,
  IconBook2,
  IconChartBar,
  IconChecklist,
  IconChevronDown,
  IconChevronRight,
  IconCreditCard,
  IconLayoutDashboard,
  IconLayoutKanban,
  IconInbox,
  IconMessages,
  IconLock,
  IconRunSprint,
  IconShieldCheck,
  IconSettings,
  IconTimelineEvent,
  IconUsersGroup,
} from "@tabler/icons-react";
import { t } from "../../modules/app/view/i18n";
import { Avatar } from "../avatar";
import { LinkIcon } from "../icons";

// MenuItem mencerminkan framework.MenuItem di Go: dikirim SSR lewat
// __INITIAL_DATA__.menu dari registry modul (framework.RegisterMenu), bukan daftar
// hardcode.
export type MenuItem = {
  key: string;
  href: string;
  labelKey: string;
  descKey?: string;
  expandLabelKey?: string;
  collapseLabelKey?: string;
  visibilityEndpoint?: string;
  atEnd?: boolean;
  children?: MenuItem[];
};

// MENU_ICONS memetakan key modul ke ikon SVG yang relevan. Modul baru yang
// belum terdaftar otomatis memakai LinkIcon sebagai cadangan.
const MENU_ICONS: Record<
  string,
  ComponentType<{ className?: string; "aria-hidden"?: boolean | "true" | "false" }>
> = {
  dashboard: IconLayoutDashboard,
  feed: IconInbox,
  messages: IconMessages,
  admin: IconShieldCheck,
  usage: IconCreditCard,
  auth: IconLock,
  tasks: IconChecklist,
  workspaces: IconUsersGroup,
  sprints: IconRunSprint,
  insights: IconChartBar,
  plan: IconTimelineEvent,
  docs: IconBook2,
  "tasks-board": IconLayoutKanban,
  "tasks-backlog": IconInbox,
  "tasks-archive": IconArchive,
};

export function menuIcon(key: string) {
  return MENU_ICONS[key] ?? LinkIcon;
}

// fallbackMenu dipakai bila SSR tidak mengirim daftar menu (mis. tes).
export const fallbackMenu: MenuItem[] = [
  { key: "dashboard", href: "/app", labelKey: "app.menu.dashboard" },
];

// menuFromInitial membaca menu modul yang dikirim SSR (__INITIAL_DATA__.menu).
export function menuFromInitial(): MenuItem[] | undefined {
  const initial = (window as unknown as { __INITIAL_DATA__?: { menu?: MenuItem[] } })
    .__INITIAL_DATA__;
  return initial?.menu;
}

// currentPath mengembalikan path halaman aktif (dibaca dari SSR/URL).
export function currentPath(): string {
  const initial = (window as unknown as { __INITIAL_DATA__?: { path?: string } })
    .__INITIAL_DATA__;
  if (initial?.path) return initial.path;
  if (typeof location !== "undefined") return location.pathname;
  return "/";
}

// menuWithUsername mengganti semua link menu sidebar menjadi ruang nama
// pengguna. Docs tetap publik dan tidak memakai prefix /{username}.
export function menuWithUsername(
  items: MenuItem[] | undefined,
  username: string | null | undefined,
): MenuItem[] | undefined {
  if (!items || !username) return items;
  const prefix = `/${username}`;
  const withPrefix = (item: MenuItem): MenuItem => {
    if (item.key === "docs") return item;
    if (item.key === "dashboard") {
      return {
        ...item,
        href: `${prefix}/app`,
        children: item.children?.map(withPrefix),
      };
    }
    const alreadyNamespaced =
      item.href === prefix || item.href.startsWith(`${prefix}/`);
    const href =
      item.key === "admin" || item.href === "/" || alreadyNamespaced
        ? item.href
        : `${prefix}${item.href}`;
    return {
      ...item,
      href,
      children: item.children?.map(withPrefix),
    };
  };
  return items.map(withPrefix);
}

// isActive melaporkan apakah item menu menunjuk halaman yang sedang dibuka.
// Hanya grup yang mencakup halaman turunan; tautan daun harus cocok persis.
export function isActive(item: MenuItem, path: string): boolean {
  if (item.children?.some((child) => isActive(child, path))) return true;

  const current = new URL(path, "http://gatra.local");
  const target = new URL(item.href, current.origin);
  if (target.pathname === "/") return current.pathname === "/";
  if (
    current.pathname !== target.pathname &&
    (!item.children?.length ||
      !current.pathname.startsWith(`${target.pathname}/`))
  ) {
    return false;
  }
  for (const [key, value] of target.searchParams) {
    if (current.searchParams.get(key) !== value) return false;
  }
  return true;
}

export type SiteNavProps = {
  /** Daftar menu (biasanya dari SSR). Default: fallback. */
  items?: MenuItem[];
  /** Path aktif; default dari SSR/URL. */
  path?: string;
  /** Tautan dinonaktifkan secara visual (mis. tamu membuka fitur privat). */
  disabled?: (item: MenuItem) => boolean;
  /** Mengambil alih navigasi internal agar host SPA dapat memperbarui URL tanpa reload. */
  onNavigate?: (href: string) => void;
  /** Label aksesibilitas nav. */
  ariaLabel?: string;
  /** Email pengguna untuk ruang nama /{username}. */
  username?: string;
  /** Username (identifier) pengguna untuk tampilan akun. */
  accountUsername?: string;
  /** Nomor telepon pengguna untuk tampilan akun. */
  accountPhone?: string;
  /** Nama tampilan pengguna untuk inisial avatar. */
  displayName?: string;
  /** Membuka panel pengaturan akun untuk pengguna aktif. */
  onUserMenuClick?: () => void;
  /** Tampilkan ikon saja untuk rail navigasi yang dipersempit. */
  iconOnly?: boolean;
  /** Kelas pembungkus tambahan (mengatur arah/scroll), mis. sidebar vs topbar. */
  className?: string;
};

const BASE =
  "inline-flex h-10 shrink-0 items-center gap-2.5 whitespace-nowrap px-2 text-sm font-medium transition";
const COMPACT_BASE =
  "inline-flex h-10 shrink-0 items-center gap-0 whitespace-nowrap px-2 text-sm font-medium transition";
const ACTIVE =
  "bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25";
const IDLE =
  "text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white";

type VisibilityChecks = Record<string, boolean>;
type CachedVisibility = { visible: boolean; checkedAt: number };
const VISIBILITY_CACHE_TTL = 30_000;

function visibilityKey(username: string, endpoint: string): string {
  return `${username}:${endpoint}`;
}

function visibilityStorageKey(username: string, endpoint: string): string {
  const value = visibilityKey(username, endpoint);
  let hash = 2166136261;
  for (let index = 0; index < value.length; index += 1) {
    hash = Math.imul(hash ^ value.charCodeAt(index), 16777619);
  }
  return `gatra:menu-visibility:${(hash >>> 0).toString(36)}`;
}

function readCachedVisibility(
  username: string,
  endpoint: string,
): boolean | undefined {
  const key = visibilityStorageKey(username, endpoint);
  try {
    const stored = window.sessionStorage.getItem(key);
    if (!stored) return undefined;
    const entry: unknown = JSON.parse(stored);
    if (
      typeof entry !== "object" ||
      entry === null ||
      !("visible" in entry) ||
      typeof entry.visible !== "boolean" ||
      !("checkedAt" in entry) ||
      typeof entry.checkedAt !== "number" ||
      entry.checkedAt > Date.now()
    ) {
      window.sessionStorage.removeItem(key);
      return undefined;
    }
    // A negative visibility result is intentionally kept for the rest of the
    // session: once the server has said "not visible", a non-admin/non-owner
    // does not need to probe the endpoint again. The server stays authoritative
    // for the actual page/API access.
    if (entry.visible === false) {
      return false;
    }
    if (Date.now() - entry.checkedAt > VISIBILITY_CACHE_TTL) {
      window.sessionStorage.removeItem(key);
      return undefined;
    }
    return entry.visible;
  } catch (error) {
    console.warn("Could not read the navigation visibility cache:", error);
    return undefined;
  }
}

function writeCachedVisibility(
  username: string,
  endpoint: string,
  visible: boolean,
): void {
  try {
    const entry: CachedVisibility = { visible, checkedAt: Date.now() };
    window.sessionStorage.setItem(
      visibilityStorageKey(username, endpoint),
      JSON.stringify(entry),
    );
  } catch (error) {
    console.warn("Could not write the navigation visibility cache:", error);
  }
}

function cachedVisibilityChecks(
  items: MenuItem[],
  username: string | undefined,
): VisibilityChecks {
  const checks: VisibilityChecks = {};
  if (!username) return checks;
  for (const item of items) {
    if (item.visibilityEndpoint) {
      const visible = readCachedVisibility(username, item.visibilityEndpoint);
      if (visible !== undefined) {
        checks[visibilityKey(username, item.visibilityEndpoint)] = visible;
      }
    }
    if (item.children) {
      Object.assign(checks, cachedVisibilityChecks(item.children, username));
    }
  }
  return checks;
}

const VISIBILITY_IN_FLIGHT = new Map<string, Promise<boolean>>();

async function checkMenuVisibility(
  item: MenuItem,
  username: string,
): Promise<boolean> {
  if (!item.visibilityEndpoint) return true;
  const endpoint = item.visibilityEndpoint;
  // A cached "not visible" result means the server already denied this user;
  // do not probe the endpoint again (avoids repeated 403s for non-admins).
  const cached = readCachedVisibility(username, endpoint);
  if (cached === false) return false;
  const key = visibilityKey(username, endpoint);
  const inFlight = VISIBILITY_IN_FLIGHT.get(key);
  if (inFlight) return inFlight;
  // A cached result is used for the first render (see cachedVisibilityChecks),
  // but a cached "visible" result must not skip the network refresh: the
  // endpoint remains the source of truth and a stale/expired grant has to be
  // revoked promptly.
  const request = (async () => {
    try {
      const response = await fetch(`/${username}${endpoint}`, {
        method: "GET",
        credentials: "include",
      });
      const visible = response.ok;
      // Only persist definitive authorization results; transient server errors
      // keep the previous cached state (if any) and allow a retry.
      if (visible || response.status === 401 || response.status === 403 || response.status === 404) {
        writeCachedVisibility(username, endpoint, visible);
      }
      return visible;
    } catch {
      return cached ?? false;
    } finally {
      VISIBILITY_IN_FLIGHT.delete(key);
    }
  })();
  VISIBILITY_IN_FLIGHT.set(key, request);
  return request;
}

function filterVisibleItems(
  items: MenuItem[],
  username: string | undefined,
  checks: VisibilityChecks,
): MenuItem[] {
  return items.flatMap((item) => {
    if (
      item.visibilityEndpoint &&
      (!username || checks[visibilityKey(username, item.visibilityEndpoint)] !== true)
    ) {
      return [];
    }
    return [
      {
        ...item,
        children: item.children
          ? filterVisibleItems(item.children, username, checks)
          : undefined,
      },
    ];
  });
}

async function resolveVisibility(
  items: MenuItem[],
  username: string,
): Promise<VisibilityChecks> {
  const checks: VisibilityChecks = {};
  await Promise.all(
    items.flatMap((item) => {
      const endpoint = item.visibilityEndpoint;
      const current = endpoint
        ? checkMenuVisibility(item, username).then((visible) => {
            checks[visibilityKey(username, endpoint)] = visible;
          })
        : Promise.resolve();
      const children = item.children
        ? resolveVisibility(item.children, username).then((result) =>
            Object.assign(checks, result),
          )
        : Promise.resolve();
      return [current, children];
    }),
  );
  return checks;
}

// NAV_WRAP adalah kelas default untuk navigasi vertikal di sidebar dan dialog
// navigasi mobile.
const NAV_WRAP_BASE =
  "flex min-h-0 flex-1 flex-col overflow-y-auto md:overflow-hidden";
const NAV_ITEMS_WRAP =
  "flex flex-col gap-1 md:min-h-0 md:flex-1 md:overflow-y-auto";
export const NAV_WRAP = `${NAV_WRAP_BASE} px-3 py-3 md:px-4 md:py-4`;
const COMPACT_NAV_WRAP = `${NAV_WRAP_BASE} px-2 py-3 md:px-2 md:py-4`;

// SiteNav adalah navigasi fitur bersama; item dapat berupa tautan atau grup
// disclosure dengan submenu.
export function SiteNav({
  items,
  path = currentPath(),
  disabled,
  onNavigate,
  ariaLabel = "Navigasi aplikasi",
  className,
  username,
  displayName,
  onUserMenuClick,
  iconOnly = false,
}: SiteNavProps) {
  const list = useMemo(
    () =>
      menuWithUsername(items ?? menuFromInitial() ?? fallbackMenu, username) ??
      fallbackMenu,
    [items, username],
  );
  const [visibilityChecks, setVisibilityChecks] = useState<VisibilityChecks>({});
  useEffect(() => {
    let active = true;
    if (!username) return () => {
      active = false;
    };
    void resolveVisibility(list, username).then((checks) => {
      if (active) setVisibilityChecks((current) => ({ ...current, ...checks }));
    });
    return () => {
      active = false;
    };
  }, [list, username]);
  const visibleList = useMemo(
    () =>
      filterVisibleItems(list, username, {
        ...cachedVisibilityChecks(list, username),
        ...visibilityChecks,
      }),
    [list, username, visibilityChecks],
  );
  const navID = useId();
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  const [unreadMessages, setUnreadMessages] = useState(0);
  useEffect(() => {
    if (!username || typeof fetch !== "function") return;
    const hasMessages = list.some((item) => item.key === "messages" || item.children?.some((child) => child.key === "messages"));
    if (!hasMessages) return;
    let active = true;
    const load = async () => {
      try {
        const res = await fetch(`/@${username}/api/messages/unread-count`, { credentials: "include" });
        const data = await res.json().catch(() => ({}));
        if (active && typeof data.count === "number") setUnreadMessages(data.count);
      } catch {
        // ignore
      }
    };
    void load();
    const timer = setInterval(load, 30000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [username, list]);
  useEffect(() => {
    const activeParents = new Set<string>();
    const collectActiveParents = (items: MenuItem[]) => {
      for (const item of items) {
        if (item.children?.length && isActive(item, path)) {
          activeParents.add(item.key);
          collectActiveParents(item.children);
        }
      }
    };
    collectActiveParents(visibleList);
    if (activeParents.size === 0) return;
    setExpanded((current) => {
      let changed = false;
      const next = { ...current };
      for (const key of activeParents) {
        if (!next[key]) {
          next[key] = true;
          changed = true;
        }
      }
      return changed ? next : current;
    });
  }, [path, visibleList]);
  const itemBase = iconOnly ? COMPACT_BASE : BASE;
  const iconClassName = "h-4 w-4 shrink-0";
  const handleNavigate = (event: MouseEvent<HTMLAnchorElement>, href: string) => {
    if (
      !onNavigate ||
      event.defaultPrevented ||
      event.button !== 0 ||
      event.metaKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.altKey ||
      (event.currentTarget.target && event.currentTarget.target !== "_self")
    ) {
      return;
    }
    const target = new URL(href, window.location.href);
    if (target.origin !== window.location.origin) return;
    event.preventDefault();
    onNavigate(`${target.pathname}${target.search}${target.hash}`);
  };
  const renderSubmenuItem = (child: MenuItem, nestedDot = false): ReactNode => {
    const childActive = isActive(child, path);
    const childOff = disabled?.(child) ?? false;
    if (childOff) {
      return (
        <span
          key={child.key}
          aria-disabled="true"
          className={`${BASE} relative cursor-not-allowed text-slate-400 opacity-50 dark:text-slate-600`}
        >
          <span
            aria-hidden="true"
            className={`absolute ${nestedDot ? "-left-[15px]" : "-left-3"} top-1/2 z-10 h-1.5 w-1.5 -translate-y-1/2 rounded-full bg-slate-300 dark:bg-slate-700`}
          />
          {child.key === "messages" && unreadMessages > 0 ? `${t(child.labelKey)} (${unreadMessages})` : t(child.labelKey)}
        </span>
      );
    }
    if (child.children?.length) {
      const isExpanded = expanded[child.key] ?? childActive;
      const submenuID = `${navID}-nav-${child.key}-submenu`;
      return (
        <div key={child.key} className="flex shrink-0 flex-col">
          <button
            type="button"
            aria-expanded={isExpanded}
            aria-controls={submenuID}
            aria-label={t(
              isExpanded
                ? child.collapseLabelKey ?? child.labelKey
                : child.expandLabelKey ?? child.labelKey,
            )}
            className={`${BASE} relative w-full justify-start focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${IDLE}`}
            onClick={() =>
              setExpanded((current) => ({
                ...current,
                [child.key]: !isExpanded,
              }))
            }
          >
            <span
              aria-hidden="true"
              className={`absolute ${nestedDot ? "-left-[15px]" : "-left-3"} top-1/2 z-10 h-1.5 w-1.5 -translate-y-1/2 rounded-full ${
                childActive
                  ? "bg-sky-500 ring-2 ring-white dark:ring-slate-950"
                  : "bg-slate-300 dark:bg-slate-700"
              }`}
            />
            {child.key === "messages" && unreadMessages > 0 ? `${t(child.labelKey)} (${unreadMessages})` : t(child.labelKey)}
            {isExpanded ? (
              <IconChevronDown aria-hidden="true" className="ml-auto h-4 w-4 shrink-0" />
            ) : (
              <IconChevronRight aria-hidden="true" className="ml-auto h-4 w-4 shrink-0" />
            )}
          </button>
          <div
            id={submenuID}
            hidden={!isExpanded}
            className="relative ml-3 flex flex-col pl-2"
          >
            {renderSubmenuItems(child.children, "nested")}
            <span
              aria-hidden="true"
              className="pointer-events-none absolute -left-1 top-0 bottom-5 z-10 border-l border-slate-200 dark:border-slate-800"
            />
          </div>
        </div>
      );
    }

    return (
      <a
        key={child.key}
        href={child.href}
        aria-current={childActive ? "page" : undefined}
        className={`${BASE} relative w-full justify-start ${IDLE}`}
        onClick={(event) => handleNavigate(event, child.href)}
      >
        <span
          aria-hidden="true"
          className={`absolute ${nestedDot ? "-left-[15px]" : "-left-3"} top-1/2 z-10 h-1.5 w-1.5 -translate-y-1/2 rounded-full ${
            childActive
              ? "bg-sky-500 ring-2 ring-white dark:ring-slate-950"
              : "bg-slate-300 dark:bg-slate-700"
          }`}
        />
        {child.key === "messages" && unreadMessages > 0 ? `${t(child.labelKey)} (${unreadMessages})` : t(child.labelKey)}
      </a>
    );
  };
  const renderSubmenuItems = (
    children: MenuItem[],
    connector: "top" | "nested" | false = false,
  ) =>
    children.map((child) => (
      <div key={child.key} className="relative">
        {renderSubmenuItem(child, connector === "nested")}
      </div>
    ));
  const regularItems = visibleList.filter((item) => !item.atEnd);
  const bottomItems = visibleList.filter((item) => item.atEnd);
  const settingsComingSoonLabel = t("app.nav.settings_coming_soon");
  const settingsLabel = t("app.nav.settings");
  // Nama yang tampil di sidebar selalu nama tampilan; username/email hanya
  // dipakai sebagai cadangan bila nama tampilan belum diisi.
  const accountLabel = displayName?.trim() || username || "";
  const renderMenuItem = (item: MenuItem) => {
    const active = isActive(item, path);
    const off = disabled?.(item) ?? false;
    const Icon = menuIcon(item.key);
    if (item.children?.length) {
      if (off) {
        return (
          <span
            key={item.key}
            aria-disabled="true"
            className={`${itemBase} ${
              iconOnly ? "justify-center" : ""
            } cursor-not-allowed text-slate-400 opacity-50 dark:text-slate-600`}
          >
            <Icon className={iconClassName} aria-hidden="true" />
            <span className={iconOnly ? "sr-only" : undefined}>
              {item.key === "messages" && unreadMessages > 0 ? `${t(item.labelKey)} (${unreadMessages})` : t(item.labelKey)}
            </span>
          </span>
        );
      }
      const isExpanded = expanded[item.key] ?? active;
      const submenuID = `${navID}-nav-${item.key}-submenu`;
      return (
        <div key={item.key} className="flex shrink-0 flex-col">
          <button
            type="button"
            aria-expanded={isExpanded}
            aria-controls={submenuID}
            aria-label={t(
              isExpanded
                ? item.collapseLabelKey ?? item.labelKey
                : item.expandLabelKey ?? item.labelKey,
            )}
            className={`${itemBase} w-full ${
              iconOnly ? "justify-center" : "justify-start"
            } focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
              active ? ACTIVE : IDLE
            }`}
            onClick={() =>
              setExpanded((current) => ({
                ...current,
                [item.key]: !isExpanded,
              }))
            }
          >
            <Icon className={iconClassName} aria-hidden="true" />
            <span className={iconOnly ? "sr-only" : undefined}>
              {item.key === "messages" && unreadMessages > 0 ? `${t(item.labelKey)} (${unreadMessages})` : t(item.labelKey)}
            </span>
            {!iconOnly && (
              isExpanded ? (
                <IconChevronDown
                  aria-hidden="true"
                  className="ml-auto h-4 w-4 shrink-0"
                />
              ) : (
                <IconChevronRight
                  aria-hidden="true"
                  className="ml-auto h-4 w-4 shrink-0"
                />
              )
            )}
          </button>
          <div
            id={submenuID}
            hidden={iconOnly || !isExpanded}
            className="relative ml-5 flex flex-col pl-2"
          >
            {renderSubmenuItems(item.children, "top")}
            <span
              aria-hidden="true"
              className="pointer-events-none absolute -left-px top-0 bottom-5 z-10 border-l border-slate-200 dark:border-slate-800"
            />
          </div>
        </div>
      );
    }
    if (off) {
      return (
        <span
          key={item.key}
          aria-disabled="true"
          className={`${itemBase} ${
            iconOnly ? "justify-center" : ""
          } cursor-not-allowed text-slate-400 opacity-50 dark:text-slate-600`}
        >
          <Icon className={iconClassName} aria-hidden="true" />
          <span className={iconOnly ? "sr-only" : undefined}>
            {item.key === "messages" && unreadMessages > 0 ? `${t(item.labelKey)} (${unreadMessages})` : t(item.labelKey)}
          </span>
        </span>
      );
    }
    return (
      <a
        key={item.key}
        href={item.href}
        aria-current={active ? "page" : undefined}
        title={iconOnly ? t(item.labelKey) : undefined}
        className={`${itemBase} ${
          iconOnly ? "justify-center" : ""
        } ${active ? ACTIVE : IDLE}`}
        onClick={(event) => handleNavigate(event, item.href)}
      >
        <Icon className={iconClassName} aria-hidden="true" />
        <span className={iconOnly ? "sr-only" : undefined}>
          {item.key === "messages" && unreadMessages > 0 ? `${t(item.labelKey)} (${unreadMessages})` : t(item.labelKey)}
        </span>
      </a>
    );
  };

  return (
    <nav
      aria-label={ariaLabel}
      className={className ?? (iconOnly ? COMPACT_NAV_WRAP : NAV_WRAP)}
    >
      <div className={NAV_ITEMS_WRAP}>{regularItems.map(renderMenuItem)}</div>
      {(bottomItems.length > 0 || username) && (
        <div className="flex shrink-0 flex-col gap-1 pt-2">
          {bottomItems.map(renderMenuItem)}
          {username && (
            onUserMenuClick ? (
              <button
                type="button"
                aria-haspopup="dialog"
                aria-label={`${accountLabel} (${settingsLabel})`}
                title={settingsLabel}
                onClick={onUserMenuClick}
                className={`flex h-10 w-full shrink-0 items-center gap-2.5 px-2 text-left text-sm font-medium text-slate-600 transition hover:bg-slate-100 hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 dark:text-slate-300 dark:hover:bg-slate-900 dark:hover:text-white ${
                  iconOnly ? "justify-center" : ""
                }`}
              >
                <span
                  aria-hidden="true"
                  className="flex h-4 w-4 shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-indigo-600 text-[7px] font-bold leading-none text-white"
                >
                  <span style={{ display: "inline-block", transform: "translateY(0.05em)", lineHeight: 1 }}>
                    {accountLabel.charAt(0).toUpperCase()}
                  </span>
                </span>
                <span className={iconOnly ? "sr-only" : undefined}>
                  {accountLabel}
                </span>
                {!iconOnly && (
                  <IconSettings
                    aria-hidden="true"
                    className="ml-auto h-4 w-4 shrink-0"
                  />
                )}
              </button>
            ) : (
              <div
                role="group"
                aria-label={`${accountLabel} (${settingsComingSoonLabel})`}
                title={settingsComingSoonLabel}
                className={`flex h-10 shrink-0 items-center gap-2.5 px-2 text-sm font-medium text-slate-400 opacity-50 dark:text-slate-600 ${
                  iconOnly ? "justify-center" : ""
                }`}
              >
                <Avatar
                  email={username ?? ""}
                  name={displayName}
                  size={16}
                  disabled
                  aria-label={`${accountLabel} (${settingsComingSoonLabel})`}
                  title={settingsComingSoonLabel}
                  className="cursor-not-allowed shadow-none hover:brightness-100"
                />
                <span className={iconOnly ? "sr-only" : undefined}>
                  {accountLabel}
                </span>
              </div>
            )
          )}
        </div>
      )}
    </nav>
  );
}
