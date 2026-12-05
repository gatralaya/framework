import type { ComponentType } from "react";
import { t } from "../../modules/index/view/i18n";
import { AuthIcon, DashboardIcon, LinkIcon, TasksIcon } from "../icons";

// MenuItem mencerminkan framework.MenuItem di Go: dikirim SSR lewat
// __INITIAL_DATA__.menu dari registry modul (framework.RegisterMenu), bukan daftar
// hardcode.
export type MenuItem = { key: string; href: string; labelKey: string; descKey?: string };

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

// isActive melaporkan apakah item menu menunjuk halaman yang sedang dibuka.
// "/" (landing) hanya cocok persis agar tidak bentrok dengan semua path.
export function isActive(item: MenuItem, path: string): boolean {
  if (item.href === "/") return path === "/";
  return path === item.href || path.startsWith(`${item.href}/`);
}

type SiteNavProps = {
  /** Daftar menu (biasanya dari SSR). Default: fallback. */
  items?: MenuItem[];
  /** Path aktif; default dari SSR/URL. */
  path?: string;
  /** Tautan dinonaktifkan secara visual (mis. tamu membuka fitur privat). */
  disabled?: (item: MenuItem) => boolean;
  /** Label aksesibilitas nav. */
  ariaLabel?: string;
  /** Kelas pembungkus tambahan (mengatur arah/scroll), mis. sidebar vs topbar. */
  className?: string;
};

const BASE =
  "inline-flex shrink-0 items-center gap-2.5 whitespace-nowrap px-4 py-2 text-sm font-medium transition";
const ACTIVE =
  "bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25";
const IDLE =
  "text-slate-600 hover:text-slate-900 dark:text-slate-400 dark:hover:text-white";

// NAV_WRAP adalah kelas default untuk bar navigasi sisi (sidebar / topbar
// mobile): horizontal + scroll saat sempit, vertikal penuh saat lebar.
export const NAV_WRAP =
  "flex gap-1 overflow-x-auto p-3 md:min-h-0 md:flex-1 md:flex-col md:overflow-y-auto md:p-4";

// SiteNav adalah navigasi fitur bersama, dipakai di semua halaman (landing,
// auth, tasks, /app). Item adalah tautan ke halaman modul — bukan tab.
export function SiteNav({
  items,
  path = currentPath(),
  disabled,
  ariaLabel = "Navigasi aplikasi",
  className = NAV_WRAP,
}: SiteNavProps) {
  const list = items ?? menuFromInitial() ?? fallbackMenu;
  return (
    <nav aria-label={ariaLabel} className={className}>
      {list.map((item) => {
        const active = isActive(item, path);
        const off = disabled?.(item) ?? false;
        const Icon = menuIcon(item.key);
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
          >
            <Icon className="h-4 w-4 shrink-0" />
            {t(item.labelKey)}
          </a>
        );
      })}
    </nav>
  );
}
