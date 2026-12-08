import { useId, useState, type ComponentType, type MouseEvent } from "react";
import { t } from "../../modules/index/view/i18n";
import { AuthIcon, DashboardIcon, LinkIcon, TasksIcon } from "../icons";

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
  children?: MenuItem[];
};

// MENU_ICONS memetakan key modul ke ikon SVG yang relevan. Modul baru yang
// belum terdaftar otomatis memakai LinkIcon sebagai cadangan.
const MENU_ICONS: Record<string, ComponentType<{ className?: string }>> = {
  dashboard: DashboardIcon,
  auth: AuthIcon,
  tasks: TasksIcon,
};

function menuIcon(key: string) {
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
      item.href === "/" || alreadyNamespaced ? item.href : `${prefix}${item.href}`;
    return {
      ...item,
      href,
      children: item.children?.map(withPrefix),
    };
  };
  return items.map(withPrefix);
}

// isActive melaporkan apakah item menu menunjuk halaman yang sedang dibuka.
// "/" (landing) hanya cocok persis agar tidak bentrok dengan semua path.
export function isActive(item: MenuItem, path: string): boolean {
  if (item.children?.some((child) => isActive(child, path))) return true;

  const current = new URL(path, "http://gatra.local");
  const target = new URL(item.href, current.origin);
  if (target.pathname === "/") return current.pathname === "/";
  if (
    current.pathname !== target.pathname &&
    !current.pathname.startsWith(`${target.pathname}/`)
  ) {
    return false;
  }
  for (const [key, value] of target.searchParams) {
    if (current.searchParams.get(key) !== value) return false;
  }
  return true;
}

type SiteNavProps = {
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
  /** Kelas pembungkus tambahan (mengatur arah/scroll), mis. sidebar vs topbar. */
  className?: string;
};

const BASE =
  "inline-flex shrink-0 items-center gap-2.5 whitespace-nowrap px-4 py-2 text-sm font-medium transition";
const ACTIVE =
  "bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25";
const IDLE =
  "text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white";

// NAV_WRAP adalah kelas default untuk navigasi vertikal di sidebar dan dialog
// navigasi mobile.
export const NAV_WRAP =
  "flex flex-col gap-1 overflow-y-auto p-3 md:min-h-0 md:flex-1 md:p-4";

// SiteNav adalah navigasi fitur bersama; item dapat berupa tautan atau grup
// disclosure dengan submenu.
export function SiteNav({
  items,
  path = currentPath(),
  disabled,
  onNavigate,
  ariaLabel = "Navigasi aplikasi",
  className = NAV_WRAP,
  username,
}: SiteNavProps) {
  const list =
    menuWithUsername(items ?? menuFromInitial() ?? fallbackMenu, username) ??
    fallbackMenu;
  const navID = useId();
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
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

  return (
    <nav aria-label={ariaLabel} className={className}>
      {list.map((item) => {
        const active = isActive(item, path);
        const off = disabled?.(item) ?? false;
        const Icon = menuIcon(item.key);
        if (item.children?.length) {
          if (off) {
            return (
              <span
                key={item.key}
                aria-disabled="true"
                className={`${BASE} cursor-not-allowed text-slate-400 opacity-50 dark:text-slate-600`}
              >
                <Icon className="h-4 w-4 shrink-0" />
                {t(item.labelKey)}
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
                className={`${BASE} w-full justify-start focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
                  active ? ACTIVE : IDLE
                }`}
                onClick={() =>
                  setExpanded((current) => ({
                    ...current,
                    [item.key]: !isExpanded,
                  }))
                }
              >
                <Icon className="h-4 w-4 shrink-0" />
                {t(item.labelKey)}
                <span aria-hidden="true" className="ml-auto">
                  {isExpanded ? "−" : "+"}
                </span>
              </button>
              <div
                id={submenuID}
                hidden={!isExpanded}
                className="ml-5 flex flex-col border-l border-slate-200 pl-2 dark:border-slate-800"
              >
                {item.children.map((child) => {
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
                          className="absolute -left-3 top-1/2 h-1.5 w-1.5 -translate-y-1/2 rounded-full bg-slate-300 dark:bg-slate-700"
                        />
                        {t(child.labelKey)}
                      </span>
                    );
                  }
                  return (
                    <a
                      key={child.key}
                      href={child.href}
                      aria-current={childActive ? "page" : undefined}
                      className={`${BASE} relative w-full justify-start ${
                        childActive
                          ? "font-semibold text-slate-900 dark:text-slate-100"
                          : IDLE
                      }`}
                      onClick={(event) => handleNavigate(event, child.href)}
                    >
                      <span
                        aria-hidden="true"
                        className={`absolute -left-3 top-1/2 h-1.5 w-1.5 -translate-y-1/2 rounded-full ${
                          childActive
                            ? "bg-sky-500 ring-2 ring-white dark:ring-slate-950"
                            : "bg-slate-300 dark:bg-slate-700"
                        }`}
                      />
                      {t(child.labelKey)}
                    </a>
                  );
                })}
              </div>
            </div>
          );
        }
        if (off) {
          return (
            <span
              key={item.key}
              aria-disabled="true"
              className={`${BASE} cursor-not-allowed text-slate-400 opacity-50 dark:text-slate-600`}
            >
              <Icon className="h-4 w-4 shrink-0" />
              {t(item.labelKey)}
            </span>
          );
        }
        return (
          <a
            key={item.key}
            href={item.href}
            aria-current={active ? "page" : undefined}
            className={`${BASE} ${active ? ACTIVE : IDLE}`}
            onClick={(event) => handleNavigate(event, item.href)}
          >
            <Icon className="h-4 w-4 shrink-0" />
            {t(item.labelKey)}
          </a>
        );
      })}
    </nav>
  );
}
