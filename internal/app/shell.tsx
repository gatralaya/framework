import type { ReactNode } from "react";
import { getLang, setLang, type Lang } from "./i18n";
import { Button } from "../components/button";
import { LogoIcon } from "../components/icons";

type Props = {
  children: ReactNode;
  /** Konten di sisi kanan header (mis. badge env atau link). */
  right?: ReactNode;
};

type AppShellProps = {
  /** Judul halaman aktif di header panel tengah. */
  title: ReactNode;
  /** Navigasi utama di panel kiri. */
  nav: ReactNode;
  /** Kontrol ringkas di header panel kanan (env + bahasa). */
  rightHeader: ReactNode;
  /** Aksi tambahan di bar atas mobile (panel kanan tersembunyi di sana). */
  mobileActions?: ReactNode;
  /** Isi panel kanan (mis. info akun + logout). */
  right?: ReactNode;
  children: ReactNode;
};

const LANGS: Lang[] = ["id", "en"];

// LangSwitch adalah pemilih bahasa ID/EN; menyimpan cookie lalu render ulang
// sehingga SSR (judul, meta) ikut berganti.
function LangSwitch() {
  const current = getLang();
  return (
    <div
      role="group"
      aria-label="Bahasa / Language"
      className="flex items-center gap-0.5 rounded-none border border-slate-200 bg-white/70 p-0.5 text-xs font-semibold shadow-sm backdrop-blur dark:border-slate-700 dark:bg-slate-900/70"
    >
      {LANGS.map((l) => (
        <Button
          key={l}
          variant="bare"
          lang={l}
          aria-pressed={current === l}
          onClick={() => setLang(l)}
          className={
            current === l
              ? "px-2.5 py-1 bg-gradient-to-r from-sky-500 to-indigo-600 text-white shadow-md shadow-indigo-500/25"
              : "px-2.5 py-1 text-slate-500 transition hover:text-slate-900 dark:text-slate-400 dark:hover:text-white"
          }
        >
          {l.toUpperCase()}
        </Button>
      ))}
    </div>
  );
}

// Backdrop adalah latar artistik bersama: grid pudar + orb melayang.
function Backdrop() {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 overflow-hidden"
    >
      <div className="grid-art absolute inset-0"></div>
      <div className="orb float-slow absolute -left-24 -top-24 h-80 w-80 bg-gradient-to-br from-sky-400/35 to-indigo-500/20"></div>
      <div className="orb float-slower absolute -right-28 top-32 h-96 w-96 bg-gradient-to-bl from-violet-400/25 to-fuchsia-400/15"></div>
    </div>
  );
}

const COLUMN =
  "border-slate-200/70 dark:border-slate-800/70";
const HEADER = `flex h-16 shrink-0 items-center border-b ${COLUMN} bg-white/60 backdrop-blur-md dark:bg-slate-950/60`;

// PageShell adalah kerangka halaman tunggal (login, tasks mandiri): header
// merek di atas dan konten terpusat yang lega.
export function PageShell({ children, right }: Props) {
  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <Backdrop />

      <header className="relative flex h-16 items-center justify-between border-b border-slate-200/70 bg-white/60 px-6 backdrop-blur-md dark:border-slate-800/70 dark:bg-slate-950/60">
        <a href="/" aria-label="Gatra" className="flex items-center">
          <LogoIcon className="h-8 w-8 shrink-0" />
        </a>
        <div className="flex items-center gap-3">
          {right}
          <LangSwitch />
        </div>
      </header>

      <main className="relative mx-auto w-full max-w-xl px-6 py-14 sm:py-20">
        {children}
      </main>
    </div>
  );
}

// AppShell adalah kerangka /app setelah login: tiga kolom tanpa gap
// (nav-left, main-panel, nav-right). Tiap kolom punya header sendiri dan
// hanya panel tengah yang menggulir. Di mobile kolom kanan disembunyikan,
// navigasi kiri menjadi tab horizontal, dan panel tengah mengisi sisa layar.
export function AppShell({
  title,
  nav,
  rightHeader,
  mobileActions,
  right,
  children,
}: AppShellProps) {
  return (
    <div className="relative h-dvh overflow-hidden">
      <Backdrop />

      <div className="relative flex h-full flex-col md:grid md:grid-cols-[clamp(240px,22vw,300px)_minmax(0,1fr)_clamp(240px,22vw,300px)] md:grid-rows-[minmax(0,1fr)]">
        {/* Bar atas mobile: logo + kontrol panel kanan. */}
        <header className={`${HEADER} justify-between px-5 md:hidden`}>
          <a href="/" aria-label="Gatra" className="flex items-center">
            <LogoIcon className="h-8 w-8 shrink-0" />
          </a>
          <div className="flex items-center gap-2">
            {rightHeader}
            {mobileActions}
            <LangSwitch />
          </div>
        </header>

        {/* Kolom kiri: logo + navigasi utama. */}
        <aside className={`flex min-h-0 flex-col border-b md:border-b-0 md:border-r ${COLUMN}`}>
          <div className={`${HEADER} hidden px-5 md:flex`}>
            <a href="/" aria-label="Gatra" className="flex items-center">
              <LogoIcon className="h-8 w-8 shrink-0" />
            </a>
          </div>
          <nav
            aria-label="Navigasi aplikasi"
            className="flex shrink-0 gap-1 overflow-x-auto p-3 md:min-h-0 md:flex-1 md:flex-col md:overflow-y-auto md:p-4"
          >
            {nav}
          </nav>
        </aside>

        {/* Kolom tengah: header judul + konten yang menggulir. */}
        <section className="flex min-h-0 min-w-0 flex-1 flex-col">
          <div className={`${HEADER} gap-2 px-6`}>{title}</div>
          <main className="min-h-0 flex-1 overflow-y-auto px-6 py-10">
            {children}
          </main>
        </section>

        {/* Kolom kanan: utilitas + akun; hanya desktop. */}
        <aside
          aria-label="Akun"
          className={`hidden min-h-0 flex-col border-l md:flex ${COLUMN}`}
        >
          <div className={`${HEADER} gap-2 px-4`}>
            {rightHeader}
            <LangSwitch />
          </div>
          <div className="min-h-0 flex-1 overflow-y-auto p-4">{right}</div>
        </aside>
      </div>
    </div>
  );
}
