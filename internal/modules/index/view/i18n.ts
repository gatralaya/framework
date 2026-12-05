import id from "../../../../locales/id.json";
import en from "../../../../locales/en.json";

export type Lang = "id" | "en";

// Sumber teks sama dengan yang dipakai Go: locales/<lang>.json.
const dicts: Record<Lang, Record<string, string>> = { id, en };

// getLang membaca bahasa: data SSR (cookie) → cookie → localStorage → browser.
export function getLang(): Lang {
  try {
    const initial = (window as unknown as { __INITIAL_DATA__?: { lang?: string } })
      .__INITIAL_DATA__;
    if (initial?.lang === "id" || initial?.lang === "en") return initial.lang;
    const m = document.cookie.match(/(?:^|;\s*)gatra_lang=(id|en)(?:;|$)/);
    if (m && (m[1] === "id" || m[1] === "en")) return m[1];
    const ls = localStorage.getItem("gatra_lang");
    if (ls === "id" || ls === "en") return ls;
    if (navigator.language?.toLowerCase().startsWith("en")) return "en";
  } catch {
    // mode privat / tanpa DOM: jatuh ke default
  }
  return "id";
}

const lang: Lang = getLang();

// t mengambil teks untuk key; {placeholder} diganti lewat vars.
export function t(key: string, vars?: Record<string, string>): string {
  let s = dicts[lang][key] ?? dicts.id[key] ?? key;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      s = s.replace(`{${k}}`, v);
    }
  }
  return s;
}

// setLang menyimpan pilihan bahasa lalu render ulang (SSR ikut berganti).
export function setLang(next: Lang): void {
  document.cookie = `gatra_lang=${next};path=/;max-age=31536000;samesite=lax`;
  try {
    localStorage.setItem("gatra_lang", next);
  } catch {
    // abaikan bila storage diblokir; cookie sudah cukup
  }
  location.reload();
}
