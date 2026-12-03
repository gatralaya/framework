import type { ReactNode } from "react";

type Props = {
  children: ReactNode;
  /** Konten di sisi kanan header (mis. badge env atau link). */
  right?: ReactNode;
};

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
          <span className="flex h-8 w-8 items-center justify-center rounded-lg bg-gradient-to-br from-sky-500 to-indigo-600 text-sm font-bold text-white shadow-md shadow-indigo-500/25">
            G
          </span>
          Gatra
        </a>
        {right}
      </header>

      <main className="relative mx-auto w-full max-w-xl px-6 py-14 sm:py-20">
        {children}
      </main>
    </div>
  );
}
