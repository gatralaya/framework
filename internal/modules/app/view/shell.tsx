import {
  cloneElement,
  isValidElement,
  useEffect,
  useState,
  type ReactNode,
} from "react";
import { getLang, setLang, t, type Lang } from "./i18n";
import { Button } from "../../../components/button";
import { BrandIcon, LogoIcon, MoonIcon, SunIcon } from "../../../components/icons";
import { Modal } from "../../../components/modal";
import { Card } from "../../../components/card";
import { Dropdown } from "../../../components/dropdown";
import { Avatar } from "../../../components/avatar";
import { logoutAndRedirect } from "../../../components/user-menu";
import { updateSettings } from "../../auth/view/api";
import {
  SiteNav,
  type MenuItem,
  type SiteNavProps,
} from "../../../components/nav";

export type Brand = { name?: string; icon?: string };

export function readBrand(): Brand | undefined {
  if (typeof window === "undefined") return undefined;
  const d = (window as unknown as { __INITIAL_DATA__?: { brand?: Brand } }).__INITIAL_DATA__;
  return d?.brand;
}

type AppShellProps = {
  /** Judul halaman aktif di header panel tengah. */
  title: ReactNode;
  /** Navigasi utama di panel kiri (mis. <SiteNav/>). */
  nav: ReactNode;
  /** Slot di atas navigasi kiri (mis. konteks/workspace aktif). */
  navHeader?: ReactNode;
  /** Kontrol ringkas (env badge). */
  rightHeader: ReactNode;
  /** Konten panel kanan di bawah kontrol aplikasi. */
  rightPanel?: ReactNode;
  /** Aksi tambahan (logout). */
  mobileActions?: ReactNode;
  /** Tampilkan kontrol bahasa dan tema di header mobile. */
  showHeaderPreferencesControls?: boolean;
  /** Tampilkan kontrol bahasa dan tema di panel kontrol kanan. */
  showControlPanelPreferencesControls?: boolean;
  /** Spasi konten utama. */
  mainClassName?: string;
  children: ReactNode;
};

type Theme = "light" | "dark";

const THEME_COOKIE = "gatra_theme";
export const THEME_EVENT = "gatra:theme";

// readTheme membaca tema dari kelas <html> yang dipasang skrip head (cookie /
// preferensi sistem), bukan state lokal, agar semua instance tetap sinkron.
function readTheme(): Theme {
  if (typeof document === "undefined") return "light";
  return document.documentElement.classList.contains("dark") ? "dark" : "light";
}

// ThemeSwitch mengganti mode terang/gelap dan menyimpan pilihan di cookie.
// Beberapa instance (bar mobile + panel kanan) disinkronkan lewat event.
export function ThemeSwitch() {
  const [theme, setTheme] = useState<Theme>(readTheme);

  useEffect(() => {
    const sync = () => setTheme(readTheme());
    window.addEventListener(THEME_EVENT, sync);
    return () => window.removeEventListener(THEME_EVENT, sync);
  }, []);

  const toggle = () => {
    const next: Theme = readTheme() === "dark" ? "light" : "dark";
    document.documentElement.classList.toggle("dark", next === "dark");
    document.cookie = `${THEME_COOKIE}=${next};path=/;max-age=31536000;samesite=lax`;
    window.dispatchEvent(new Event(THEME_EVENT));
  };

  const label =
    theme === "dark" ? t("common.theme.light") : t("common.theme.dark");

  return (
    <Button
      variant="bare"
      onClick={toggle}
      aria-pressed={theme === "dark"}
      aria-label={label}
      className="inline-flex h-8 w-8 shrink-0 items-center justify-center border-0 bg-transparent shadow-none text-slate-500 transition hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
    >
      {theme === "dark" ? (
        <SunIcon className="h-4 w-4" />
      ) : (
        <MoonIcon className="h-4 w-4" />
      )}
    </Button>
  );
}

const LANGS: Lang[] = ["id", "en"];

// PageTitle adalah judul halaman di header panel tengah.
export function PageTitle({ children }: { children: ReactNode }) {
  return (
    <h1 className="min-w-0 truncate text-sm font-semibold tracking-tight sm:text-base">
      {children}
    </h1>
  );
}

// LangSwitch adalah pemilih bahasa ID/EN; menyimpan cookie lalu render ulang
// sehingga SSR (judul, meta) ikut berganti.
export function LangSwitch({
  onSelect,
}: {
  onSelect?: (language: Lang) => void;
} = {}) {
  const current = getLang();
  return (
    <div
      role="group"
      aria-label="Bahasa / Language"
      className="inline-flex h-6 items-center gap-0.25 rounded border border-slate-200 bg-white/70 p-0.25 text-[10px] font-semibold shadow-sm backdrop-blur dark:border-slate-700 dark:bg-slate-900/70"
    >
      {LANGS.map((l) => (
        <Button
          key={l}
          variant="bare"
          lang={l}
          aria-pressed={current === l}
          onClick={() => (onSelect ? onSelect(l) : setLang(l))}
          className={
            current === l
              ? "inline-flex h-full items-center justify-center px-1.5 bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25"
              : "inline-flex h-full items-center justify-center px-1.5 text-slate-500 transition hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
          }
        >
          {l.toUpperCase()}
        </Button>
      ))}
    </div>
  );
}

// Backdrop adalah latar artistik landing (grid pudar + orb melayang). Halaman
// after-login tidak memakainya agar latar solid dan bebas distraksi.

const COLUMN =
  "border-slate-200/70 dark:border-slate-800/70";
const HEADER = `flex h-14 shrink-0 items-center border-b md:h-16 ${COLUMN} bg-white/60 backdrop-blur-md dark:bg-slate-950/60`;

function BrandMark() {
  const brand = readBrand();
  const name = brand?.name || "Gatra Framework";
  return (
    <a href="/" aria-label={name} className="flex items-center text-slate-900 dark:text-white">
      {brand?.icon ? (
        <BrandIcon src={brand.icon} className="h-6 w-6 shrink-0 md:h-8 md:w-8" />
      ) : (
        <LogoIcon className="h-6 w-6 shrink-0 md:h-8 md:w-8" />
      )}
    </a>
  );
}

type SiteShellProps = {
  children: ReactNode;
  /** Judul halaman di header panel tengah (mis. <PageTitle>). */
  title?: ReactNode;
  /** Daftar menu modul (dari SSR, fallback currentPath()). */
  menu?: MenuItem[];
  /** Path aktif, termasuk query yang menentukan submenu terpilih. */
  navPath?: string;
  /** Slot di atas navigasi kiri (mis. konteks/workspace aktif). */
  navHeader?: ReactNode;
  /** Navigasi client-side untuk host SPA. */
  onNavigate?: (href: string) => void;
  /** Email pengguna untuk ruang nama link navigasi. */
  username?: string;
  /** Nama tampilan pengguna untuk inisial avatar. */
  displayName?: string;
  /** Item menu yang dinonaktifkan untuk pengguna saat ini. */
  navDisabled?: (item: MenuItem) => boolean;
  /** Lebar konten utama; default cocok untuk formulir. */
  contentClassName?: string;
  /** Spasi konten halaman. */
  mainClassName?: string;
  /** Kontrol di header panel tengah (mis. env badge). */
  headerActions?: ReactNode;
  /** Tampilkan kontrol bahasa dan tema di header mobile. */
  showHeaderPreferencesControls?: boolean;
  /** Tampilkan kontrol bahasa dan tema di panel kontrol kanan. */
  showControlPanelPreferencesControls?: boolean;
  /** Konten panel kanan di bawah kontrol aplikasi. */
  rightPanel?: ReactNode;
  /** Tautan kecil di samping switch bahasa (mis. tautan masuk). */
  headerTrailing?: ReactNode;
};

// SiteShell membungkus entry mandiri Auth; halaman fitur privat dikomposisi AppShell.
export function SiteShell({
  children,
  title,
  menu,
  navPath,
  navHeader,
  onNavigate,
  username,
  displayName,
  navDisabled,
  contentClassName = "max-w-xl",
  mainClassName,
  headerActions,
  showHeaderPreferencesControls = true,
  showControlPanelPreferencesControls = true,
  rightPanel,
  headerTrailing,
}: SiteShellProps) {
  return (
    <AppShell
      title={title}
      nav={
        <SiteNav
          items={menu}
          path={navPath}
          disabled={navDisabled}
          onNavigate={onNavigate}
          username={username}
          displayName={displayName}
        />
      }
      navHeader={navHeader}
      rightHeader={headerActions}
      rightPanel={rightPanel}
      mobileActions={headerTrailing}
      showHeaderPreferencesControls={showHeaderPreferencesControls}
      showControlPanelPreferencesControls={showControlPanelPreferencesControls}
      mainClassName={mainClassName}
    >
      <div className={`mx-auto w-full ${contentClassName}`}>{children}</div>
    </AppShell>
  );
}

// AppShell adalah kerangka /app: sidebar nav (SiteNav) + panel tengah +
// panel kontrol kanan. Hanya panel tengah yang menggulir; di mobile kolom
// kanan disembunyikan dan navigasi menjadi bar horizontal.
export function AppShell({
  title,
  nav,
  navHeader,
  rightHeader,
  rightPanel,
  mobileActions,
  showHeaderPreferencesControls = true,
  showControlPanelPreferencesControls = true,
  mainClassName = "px-3 py-3 sm:px-6 sm:py-6",
  children,
}: AppShellProps) {
  const [mobileNavOpen, setMobileNavOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [accountPanelOpen, setAccountPanelOpen] = useState(false);
  const [displayNameSaving, setDisplayNameSaving] = useState(false);
  const sidebarToggleLabel = t(
    sidebarCollapsed ? "app.nav.expand_sidebar" : "app.nav.collapse_sidebar",
  );
  const siteNav =
    isValidElement<SiteNavProps>(nav) && nav.type === SiteNav ? nav : null;
  const accountEmail = siteNav?.props.username;
  const accountUsername = siteNav?.props.accountUsername ?? "";
  const accountPhone = siteNav?.props.accountPhone ?? "";
  // Nama tampilan sudah dibawa oleh SiteNav dari sesi yang terverifikasi;
  // jangan memeriksa sesi untuk kedua kalinya di sini.
  const navDisplayName = siteNav?.props.displayName ?? "";
  const [accountDisplayName, setAccountDisplayName] = useState(navDisplayName);
  const [displayNameDraft, setDisplayNameDraft] = useState(navDisplayName);
  const [phoneDraft, setPhoneDraft] = useState("");
  const [waDevices, setWaDevices] = useState<any[]>([]);
  const [waLoading, setWaLoading] = useState(false);
  const [waCreating, setWaCreating] = useState(false);
  const [waError, setWaError] = useState("");
  const [waToken, setWaToken] = useState("");
  const [waTokenError, setWaTokenError] = useState("");
  const [waTo, setWaTo] = useState("");
  const [waType, setWaType] = useState("text");
  const [waText, setWaText] = useState("");
  const [waMediaUrl, setWaMediaUrl] = useState("");
  const [waSending, setWaSending] = useState(false);
  const [waSendError, setWaSendError] = useState("");
  const [waSendResult, setWaSendResult] = useState("");
  const [qrTick, setQrTick] = useState(0);
  const [emailDraft, setEmailDraft] = useState(accountEmail && accountEmail.includes("@") ? accountEmail : "");
  const [usernameDraft, setUsernameDraft] = useState("");
  const [accountError, setAccountError] = useState("");
  const [settingsTab, setSettingsTab] = useState<"account" | "preferences" | "whatsapp">("account");

  useEffect(() => {
    const handler = (event: Event) => {
      const tab = (event as CustomEvent<{ tab?: string }>).detail?.tab;
      if (tab === "account" || tab === "preferences" || tab === "whatsapp") {
        setSettingsTab(tab);
      }
      setAccountPanelOpen(true);
    };
    window.addEventListener("gatra:open-settings", handler);
    return () => window.removeEventListener("gatra:open-settings", handler);
  }, []);

  useEffect(() => {
    if (accountUsername && !accountUsername.includes("@")) {
      setUsernameDraft(accountUsername);
    }
  }, [accountUsername]);
  useEffect(() => {
    setAccountDisplayName(navDisplayName);
    setDisplayNameDraft(navDisplayName);
    setEmailDraft(accountEmail && accountEmail.includes("@") ? accountEmail : "");
    setPhoneDraft(accountPhone);
  }, [accountEmail, navDisplayName, accountPhone]);

  const loadWaDevices = async () => {
    setWaLoading(true);
    setWaError("");
    try {
      const res = await fetch("/api/whatsapp/devices", { credentials: "include" });
      if (!res.ok) {
        if (res.status === 401) throw new Error("sesi tidak valid, silakan login ulang");
        throw new Error("gagal memuat perangkat (" + res.status + ")");
      }
      const data = await res.json();
      setWaDevices(Array.isArray(data.devices) ? data.devices : []);
    } catch (err) {
      setWaError(err instanceof Error ? err.message : "error");
    } finally {
      setWaLoading(false);
    }
  };

  const loadWaToken = async () => {
    setWaTokenError("");
    try {
      const res = await fetch("/api/whatsapp/token", { credentials: "include" });
      if (!res.ok) {
        if (res.status === 401) throw new Error("sesi tidak valid, silakan login ulang");
        throw new Error("gagal mengambil token (" + res.status + ")");
      }
      const data = await res.json();
      setWaToken(typeof data.token === "string" ? data.token : "");
    } catch (err) {
      setWaTokenError(err instanceof Error ? err.message : "error");
    }
  };

  const regenerateWaToken = async () => {
    setWaTokenError("");
    try {
      const res = await fetch("/api/auth/token/regenerate", {
        method: "POST",
        credentials: "include",
      });
      if (!res.ok) {
        if (res.status === 401) throw new Error("sesi tidak valid, silakan login ulang");
        throw new Error("gagal regenerate token (" + res.status + ")");
      }
      const data = await res.json();
      setWaToken(typeof data.token === "string" ? data.token : "");
    } catch (err) {
      setWaTokenError(err instanceof Error ? err.message : "error");
    }
  };

  const sendWaMessage = async () => {
    setWaSendError("");
    setWaSendResult("");
    const recipients = waTo
      .split(",")
      .map((v) => v.trim())
      .filter((v) => v !== "");
    if (recipients.length === 0) {
      setWaSendError("nomor tujuan wajib diisi");
      return;
    }
    if (waType !== "text" && !waMediaUrl.trim()) {
      setWaSendError("media URL wajib diisi");
      return;
    }
    for (const r of recipients) {
      if (!/^\+?[0-9]{9,15}$/.test(r.replace(/[\s-]/g, ""))) {
        setWaSendError("nomor tidak valid: " + r);
        return;
      }
    }
    setWaSending(true);
    try {
      const sent: string[] = [];
      setWaSendResult("0/" + recipients.length + " pending");
      for (const recipient of recipients) {
        const res = await fetch("/api/whatsapp/send", {
          method: "POST",
          credentials: "include",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
          to: recipient,
          type: waType,
          text: waText,
          media_url: waMediaUrl,
        }),
        });
        const data = await res.json().catch(() => ({}));
        if (!res.ok) {
          throw new Error(data?.error || "gagal mengirim pesan (" + res.status + ")");
        }
        sent.push(data?.to || recipient);
        setWaSendResult(sent.length + "/" + recipients.length + " terkirim");
      }
      setWaSendResult(recipients.length + "/" + recipients.length + " sent");
      setWaText("");
      setWaMediaUrl("");
      window.setTimeout(() => setWaSendResult(""), 4000);
    } catch (err) {
      setWaSendError(err instanceof Error ? err.message : "error");
    } finally {
      setWaSending(false);
    }
  };

  const copyWaToken = async () => {
    setWaTokenError("");
    try {
      const res = await fetch("/api/whatsapp/token", { credentials: "include" });
      if (!res.ok) {
        if (res.status === 401) throw new Error("sesi tidak valid, silakan login ulang");
        throw new Error("gagal mengambil token (" + res.status + ")");
      }
      const data = await res.json();
      const token = typeof data.token === "string" ? data.token : "";
      setWaToken(token);
      if (token && navigator.clipboard) {
        await navigator.clipboard.writeText(token);
      }
    } catch (err) {
      setWaTokenError(err instanceof Error ? err.message : "error");
    }
  };

  useEffect(() => {
    if (!accountPanelOpen || settingsTab !== "whatsapp") return;
    void loadWaDevices();
    const timer = window.setInterval(() => void loadWaDevices(), 5000);
    return () => window.clearInterval(timer);
  }, [accountPanelOpen, settingsTab]);

  useEffect(() => {
    if (!accountPanelOpen || settingsTab !== "whatsapp") return;
    void loadWaToken();
  }, [accountPanelOpen, settingsTab]);

  useEffect(() => {
    if (!accountPanelOpen || settingsTab !== "whatsapp") return;
    const timer = window.setInterval(() => setQrTick((n) => n + 1), 10000);
    return () => window.clearInterval(timer);
  }, [accountPanelOpen, settingsTab]);


  const desktopNav = siteNav
    ? cloneElement(siteNav, {
        iconOnly: sidebarCollapsed,
        displayName: navDisplayName,
        onUserMenuClick: () => setAccountPanelOpen(true),
      })
    : nav;
  const mobileNav = siteNav
    ? cloneElement(siteNav, {
        displayName: navDisplayName,
        onUserMenuClick: () => {
          setMobileNavOpen(false);
          setAccountPanelOpen(true);
        },
      })
    : nav;

  return (
    <div className="relative h-dvh overflow-hidden bg-slate-50 dark:bg-slate-950">
      <div
        className={`relative flex h-full flex-col md:grid md:grid-rows-[minmax(0,1fr)] ${
          sidebarCollapsed
            ? "md:grid-cols-[4rem_minmax(0,1fr)]"
            : "md:grid-cols-[clamp(240px,22vw,300px)_minmax(0,1fr)_clamp(240px,22vw,300px)]"
        }`}
      >
        {/* Bar atas mobile: logo, hamburger menu, dan kontrol utilitas. */}
        <header className={`${HEADER} relative z-[60] justify-between gap-2 px-3 md:hidden`}>
          <div className="flex min-w-0 items-center gap-2">
            <Button
              variant="bare"
              type="button"
              aria-label={t("app.nav.open")}
              aria-haspopup="dialog"
              aria-expanded={mobileNavOpen}
              onClick={() => setMobileNavOpen(true)}
              className="inline-flex h-6 w-6 shrink-0 items-center justify-center border border-slate-200 bg-white/70 text-slate-500 shadow-sm backdrop-blur transition hover:text-slate-900 dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-400 dark:hover:text-white"
            >
              <svg
                aria-hidden="true"
                viewBox="0 0 24 24"
                className="h-3 w-3"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
                strokeLinecap="round"
              >
                <path d="M4 6h16M4 12h16M4 18h16" />
              </svg>
            </Button>
            <BrandMark />
          </div>
          <div className="flex shrink-0 items-center gap-1">
            {showHeaderPreferencesControls && (
              <>
                <LangSwitch />
                <ThemeSwitch />
              </>
            )}
            {mobileActions}
          </div>
        </header>

        {/* Kolom kiri: logo + navigasi utama. */}
        <aside className={`hidden min-h-0 flex-col border-b md:flex md:border-b-0 md:border-r ${COLUMN}`}>
          <div className={`${HEADER} hidden md:flex gap-2 px-5`}>
            <BrandMark />
            {!sidebarCollapsed && navHeader}
          </div>
          {desktopNav}
        </aside>

        {/* Kolom tengah: header judul + kontrol + konten yang menggulir. */}
        <section
          data-app-shell-main="true"
          className="flex min-h-0 min-w-0 flex-1 flex-col"
        >
          <div className={`${HEADER} relative z-50 justify-between gap-2 px-3 md:z-auto md:px-6`}>
            <div className="flex min-w-0 items-center gap-3">
              <Button
                variant="bare"
                aria-label={sidebarToggleLabel}
                aria-pressed={sidebarCollapsed}
                title={sidebarToggleLabel}
                onClick={() => setSidebarCollapsed((collapsed) => !collapsed)}
                className="hidden h-8 w-8 shrink-0 items-center justify-center border border-slate-200 bg-white/70 text-slate-500 shadow-sm backdrop-blur transition hover:text-slate-900 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 md:inline-flex dark:border-slate-700 dark:bg-slate-900/70 dark:text-slate-400 dark:hover:text-white"
              >
                <svg
                  aria-hidden="true"
                  viewBox="0 0 24 24"
                  className="h-4 w-4"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="2"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                >
                  <path
                    d={
                      sidebarCollapsed
                        ? "m9 18 6-6-6-6"
                        : "m15 18-6-6 6-6"
                    }
                  />
                </svg>
              </Button>
              {title}
            </div>
            <div className="flex shrink-0 items-center gap-2">
              {rightHeader}
            </div>
          </div>
          <main className={`min-h-0 flex-1 overflow-y-auto ${mainClassName}`}>
            {children}
          </main>
        </section>

        {/* Kolom kanan: header kontrol + badan kosong (spacer) di desktop. */}
        <aside
          aria-label="Kontrol aplikasi"
          className={`${
            sidebarCollapsed ? "hidden" : "hidden md:flex"
          } min-h-0 flex-col border-l ${COLUMN}`}
        >
          <div className={`${HEADER} justify-end gap-1.5 px-4`}>
            {showControlPanelPreferencesControls && (
              <>
                <LangSwitch />
                <ThemeSwitch />
              </>
            )}
            {mobileActions}
          </div>
          {rightPanel && (
            <div className="tasks-scroll min-h-0 flex-1 overflow-y-auto border-t border-slate-200/70 dark:border-slate-800/70">
              {rightPanel}
            </div>
          )}
        </aside>
      </div>
      <Modal
        open={mobileNavOpen}
        title={t("app.nav.title")}
        closeLabel={t("app.nav.close")}
        onClose={() => setMobileNavOpen(false)}
      >
        <div
        onClick={(event) => {
          if (event.target instanceof Element && event.target.closest("a")) {
            setMobileNavOpen(false);
          }
        }}
        >
        {navHeader && (
          <div className="border-b border-slate-200 px-3 py-3 dark:border-slate-800">
            {navHeader}
          </div>
        )}
        {mobileNav}
        </div>
      </Modal>
      <Modal
        open={accountPanelOpen}
        title={t("app.nav.settings")}
        description={t("app.settings.description")}
        closeLabel={t("app.nav.close_settings")}
        layout="task-main"
        onClose={() => setAccountPanelOpen(false)}
      >
        <div className="space-y-6 p-4 sm:p-6">
          <div className="flex gap-2 border-b border-slate-200 pb-3 dark:border-slate-800">
            {(["account", "preferences", "whatsapp"] as const).map((tab) => (
              <button
                key={tab}
                type="button"
                onClick={() => setSettingsTab(tab)}
                className={`rounded-lg px-3 py-1.5 text-sm font-medium transition ${
                  settingsTab === tab
                    ? "bg-slate-900 text-white dark:bg-slate-100 dark:text-slate-900"
                    : "text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
                }`}
              >
                {tab === "account"
                  ? t("app.settings.account")
                  : tab === "preferences"
                    ? t("app.settings.preferences")
                    : t("app.settings.whatsapp")}
              </button>
            ))}
          </div>
          {settingsTab === "account" && (
          <section className="space-y-3">
            <h3 className="text-sm font-semibold">
              {t("app.settings.account")}
            </h3>
            {accountEmail && (
              <>
              <Card className="flex min-w-0 items-center gap-3">
                <Avatar
                  email={accountEmail}
                  name={accountDisplayName}
                  size={40}
                  disabled
                  className="cursor-default shadow-none hover:brightness-100"
                />
                <div className="min-w-0 space-y-1">
                  <p className="text-xs text-slate-500 dark:text-slate-400">
                    {t("auth.card.account_as")}
                  </p>
                  <p className="truncate text-sm font-medium">{accountUsername || accountEmail}</p>
                </div>
              </Card>
              <div className="flex gap-2">
                <input
                  className="input flex-1 border-slate-200 dark:border-slate-800"
                  value={usernameDraft}
                  onChange={(e) => setUsernameDraft(e.target.value)}
                  maxLength={32}
                  placeholder={t("auth.form.username_ph")}
                  aria-label={t("auth.form.username")}
                />
              </div>
              <div className="flex gap-2">
                <input
                  className="input flex-1 border-slate-200 dark:border-slate-800"
                  value={phoneDraft}
                  onChange={(e) => setPhoneDraft(e.target.value)}
                  maxLength={20}
                  placeholder={t("auth.form.phone_ph")}
                  aria-label={t("auth.form.phone")}
                />
              </div>
              <div className="flex gap-2">
                <input
                  className="input flex-1 border-slate-200 dark:border-slate-800"
                  value={emailDraft}
                  onChange={(e) => setEmailDraft(e.target.value)}
                  maxLength={254}
                  placeholder={t("auth.form.email_ph")}
                                    aria-label={t("auth.form.email")}
                />
              </div>
              <div className="flex gap-2">
                <input
                  className="input flex-1 border-slate-200 dark:border-slate-800"
                  value={displayNameDraft}
                  onChange={(e) => setDisplayNameDraft(e.target.value)}
                  maxLength={50}
                  placeholder={t("auth.onboarding.name_sub")}
                  aria-label={t("auth.onboarding.name_title")}
                />
              </div>
              {accountError && (
                <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
                  {accountError}
                </p>
              )}
              <div className="flex gap-2">
                <Button
                  variant="secondary"
                  className="border-slate-200 dark:border-slate-800"
                  disabled={
                    displayNameSaving ||
                    (!usernameDraft.trim() &&
                      !phoneDraft.trim() &&
                      !emailDraft.trim() &&
                      !displayNameDraft.trim())
                  }
                  onClick={async () => {
                    setDisplayNameSaving(true);
                    setAccountError("");
                    try {
                      await updateSettings({
                        username: usernameDraft,
                        phone: phoneDraft,
                        email: emailDraft,
                        display_name: displayNameDraft,
                      });
                      setAccountDisplayName(displayNameDraft.trim());
                    } catch (err: unknown) {
                      setAccountError(
                        err instanceof Error ? err.message : t("err.user_failed"),
                      );
                    } finally {
                      setDisplayNameSaving(false);
                    }
                  }}
                >
                  {displayNameSaving ? t("auth.form.loading") : t("auth.onboarding.name_save")}
                </Button>
              </div>
              </>
            )}
          </section>
          )}

          {settingsTab === "preferences" && (
          <section className="space-y-3">
            <h3 className="text-sm font-semibold">
              {t("app.settings.preferences")}
            </h3>
            <Card className="divide-y divide-slate-200 p-0 dark:divide-slate-800">
              <div className="flex items-center justify-between gap-4 p-4">
                <div>
                  <h4 className="text-sm font-medium">
                    {t("app.settings.language")}
                  </h4>
                  <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                    {t("app.settings.language_description")}
                  </p>
                </div>
                <LangSwitch />
              </div>
              <div className="flex items-center justify-between gap-4 p-4">
                <div>
                  <h4 className="text-sm font-medium">
                    {t("app.settings.theme")}
                  </h4>
                  <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
                    {t("app.settings.theme_description")}
                  </p>
                </div>
                <ThemeSwitch />
              </div>
            </Card>
          </section>
          )}

          {settingsTab === "whatsapp" && (
            <section className="space-y-3">
              <div className="flex items-center justify-between gap-2">
                <h3 className="text-sm font-semibold">
                  {t("app.settings.whatsapp")}
                </h3>
                {waDevices.length === 0 && (
                  <Button
                    variant="secondary"
                    className="border-slate-200 dark:border-slate-800"
                    disabled={waCreating}
                    onClick={async () => {
                      setWaCreating(true);
                      setWaError("");
                      try {
                        const res = await fetch("/api/whatsapp/devices", {
                          method: "POST",
                          headers: { "Content-Type": "application/json" },
                          body: JSON.stringify({ label: "Perangkat saya" }),
                          credentials: "include",
                        });
                        if (!res.ok) throw new Error("gagal membuat perangkat");
                        await loadWaDevices();
                      } catch (err) {
                        setWaError(err instanceof Error ? err.message : "error");
                      } finally {
                        setWaCreating(false);
                      }
                    }}
                  >
                    {waCreating ? t("auth.form.loading") : "Hubungkan WhatsApp"}
                  </Button>
                )}
              </div>
              {waError && (
                <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
                  {waError}
                </p>
              )}
              <Card className="space-y-2 p-3">
                <h4 className="text-sm font-medium">Kirim pesan</h4>
                <input
                  className="input w-full border-slate-200 dark:border-slate-800"
                  placeholder="Nomor tujuan (pisahkan dengan koma)"
                  value={waTo}
                  onChange={(e) => setWaTo(e.target.value)}
                />
                <div className="w-full">
                <Dropdown
                  id="wa-type"
                  ariaLabel="Tipe pesan"
                  value={waType}
                  options={[
                    { value: "text", label: "Teks" },
                    { value: "image", label: "Gambar" },
                    { value: "video", label: "Video" },
                    { value: "document", label: "Dokumen" },
                  ]}
                  onChange={(v) => setWaType(v)}
                  triggerClassName="w-full !px-3 !py-2 !text-sm justify-between"
                />
                </div>
                {waType !== "text" && (
                  <>
                    <input
                      type="file"
                      className="input w-full border-slate-200 dark:border-slate-800"
                      accept={
                        waType === "image"
                          ? "image/*"
                          : waType === "video"
                            ? "video/*"
                            : "*/*"
                      }
                      onChange={(e) => {
                        const file = e.target.files?.[0];
                        if (!file) return;
                        const reader = new FileReader();
                        reader.onload = () => {
                          if (typeof reader.result === "string") {
                            setWaMediaUrl(reader.result);
                          }
                        };
                        reader.readAsDataURL(file);
                      }}
                    />
                    <input
                      className="input w-full border-slate-200 dark:border-slate-800"
                      placeholder="atau URL media"
                      value={waMediaUrl}
                      onChange={(e) => setWaMediaUrl(e.target.value)}
                    />
                    {waType === "image" && waMediaUrl && (
                      <img
                        src={waMediaUrl}
                        alt="Preview"
                        className="h-32 w-32 rounded border border-slate-200 object-cover dark:border-slate-800"
                      />
                    )}
                  </>
                )}
                <textarea
                  className="input w-full border-slate-200 dark:border-slate-800"
                  placeholder="Pesan / caption"
                  value={waText}
                  onChange={(e) => setWaText(e.target.value)}
                  rows={3}
                />
                <Button
                  variant="secondary"
                  className="w-full border-slate-200 dark:border-slate-800 sm:w-auto"
                  disabled={waSending || !waTo.trim() || (waType === "text" && !waText.trim())}
                  onClick={() => void sendWaMessage()}
                >
                  {waSending ? "Mengirim..." : "Kirim"}
                </Button>
                {waSendResult && (
                  <p className="text-xs text-emerald-600 dark:text-emerald-400">{waSendResult}</p>
                )}
                {waSendError && (
                  <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
                    {waSendError}
                  </p>
                )}
              </Card>
              {waLoading && waDevices.length === 0 ? (
                <p className="text-xs text-slate-500">{t("auth.form.loading")}</p>
              ) : waDevices.length === 0 ? (
                <Card className="p-4 text-sm text-slate-600 dark:text-slate-300">
                  Belum ada perangkat. Tambah perangkat lalu pindai QR.
                </Card>
              ) : (
                <div className="space-y-3">
                  {waDevices.map((d: any) => (
                    <Card key={d.id} className="p-3 text-sm text-slate-600 dark:text-slate-300 space-y-1">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-medium">{d.label || d.id}</span>
                      </div>
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-2 text-xs">
                          <span
                            className={`inline-block h-2.5 w-2.5 rounded-full ${
                              d.connected ? "bg-emerald-500" : "bg-slate-400"
                            }`}
                            aria-hidden="true"
                          />
                          <span className={d.connected ? "font-medium text-emerald-600 dark:text-emerald-400" : "text-slate-500 dark:text-slate-400"}>
                            {d.connected ? "terhubung" : d.paired ? "terpairing" : "belum terpairing"}
                          </span>
                        </div>
                        <Button
                          variant="secondary"
                          className="border-slate-200 dark:border-slate-800"
                          onClick={async () => {
                            try {
                              const res = await fetch(`/api/whatsapp/devices/${d.id}`, {
                                method: "DELETE",
                                credentials: "include",
                              });
                              if (!res.ok) throw new Error("gagal menghapus");
                              await loadWaDevices();
                            } catch (err) {
                              setWaError(err instanceof Error ? err.message : "error");
                            }
                          }}
                        >
                          Hapus
                        </Button>
                      </div>
                      {!d.paired && (
                        <div className="flex flex-col items-center gap-2">
                          {d.qr_ready ? (
                            <img
                              src={`/api/whatsapp/devices/${d.id}/qr?t=${qrTick}`}
                              alt="QR WhatsApp"
                              className="h-32 w-32 border border-slate-200 bg-white p-1 dark:border-slate-700"
                            />
                          ) : (
                            <div className="h-32 w-32 animate-pulse rounded border border-slate-200 bg-slate-200 dark:border-slate-800 dark:bg-slate-800" />
                          )}
                          <p className="text-xs text-slate-500 dark:text-slate-400">
                            Pindai dengan WhatsApp di ponsel Anda.
                          </p>
                        </div>
                      )}

                    </Card>
                  ))}
                </div>
              )}
              <Card className="space-y-2 p-3">
                <h4 className="text-sm font-medium">Token API</h4>
                <p className="text-xs text-slate-500 dark:text-slate-400">
                  Gunakan token ini pada header Authorization: Bearer untuk API WhatsApp.
                </p>
                <div className="flex gap-2">
                  <Button
                    variant="secondary"
                    className="border-slate-200 dark:border-slate-800"
                    onClick={() => void copyWaToken()}
                  >
                    Salin token
                  </Button>
                  <Button
                    variant="secondary"
                    className="border-slate-200 dark:border-slate-800"
                    onClick={() => void regenerateWaToken()}
                  >
                    Regenerate token
                  </Button>
                </div>
                {waToken && (
                  <input
                    readOnly
                    value={waToken}
                    className="input w-full border-slate-200 text-xs dark:border-slate-800"
                  />
                )}
                {waTokenError && (
                  <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
                    {waTokenError}
                  </p>
                )}
              </Card>
            </section>
          )}

          <div className="border-t border-slate-200 pt-4 dark:border-slate-800">
            <Button
              variant="secondary"
              onClick={() => void logoutAndRedirect()}
              className="w-full justify-center border-slate-200 dark:border-slate-800"
            >
              {t("auth.card.logout")}
            </Button>
          </div>
        </div>
      </Modal>
    </div>
  );
}
