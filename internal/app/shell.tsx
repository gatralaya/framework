import type { ReactNode } from "react";
import { getLang, setLang, type Lang } from "./i18n";
import { Button } from "../components/button";

type Props = {
  children: ReactNode;
  /** Konten di sisi kanan header (mis. badge env atau link). */
  right?: ReactNode;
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

// PageShell adalah kerangka bersama halaman aplikasi: latar artistik
// (grid pudar + orb melayang), header merek, dan konten terpusat yang lega.
export function PageShell({ children, right }: Props) {
  return (
    <div className="relative min-h-screen overflow-x-hidden">
      <div
        aria-hidden="true"
        className="pointer-events-none absolute inset-0 overflow-hidden"
      >
        <div className="grid-art absolute inset-0"></div>
        <div className="orb float-slow absolute -left-24 -top-24 h-80 w-80 bg-gradient-to-br from-sky-400/35 to-indigo-500/20"></div>
        <div className="orb float-slower absolute -right-28 top-32 h-96 w-96 bg-gradient-to-bl from-violet-400/25 to-fuchsia-400/15"></div>
      </div>

      <header className="relative flex h-16 items-center justify-between border-b border-slate-200/70 bg-white/60 px-6 backdrop-blur-md dark:border-slate-800/70 dark:bg-slate-950/60">
        <a
          href="/"
          className="flex items-center gap-2.5 font-semibold tracking-tight"
        >
          <svg
            viewBox="0 0 800 700"
            className="h-8 w-8 shrink-0"
            fill="currentColor"
            aria-hidden="true"
          >
            <path
              fillRule="evenodd"
              d="M100 0h600v100h100v500h-100v100h-600v-100h-100v-500h100z M200 200h600v100h-500v100h300v100h-400z"
            />
          </svg>
          Gatra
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
