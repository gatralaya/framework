import { useEffect, useState } from "react";
import { t } from "../../modules/app/view/i18n";
import { logout, me } from "../../modules/auth/view/api";
import { Avatar } from "../avatar";

// SessionUser adalah bentuk minimal sesi yang dibutuhkan header.
export type SessionUser = { id: string; email: string; username?: string; phone?: string; contact_email?: string; display_name?: string };

export async function logoutAndRedirect() {
  await logout();
  window.location.href = "/login";
}

// useCurrentUser mengambil sesi aktif saat hidrasi. initialUser hanya untuk
// seed awal; hasil /api/auth/me tetap sumber kebenaran.
export function useCurrentUser(initialUser: SessionUser | null = null) {
  const [user, setUser] = useState<SessionUser | null>(initialUser);
  const [loading, setLoading] = useState(initialUser === null);

  useEffect(() => {
    let cancelled = false;
    let retryDelay = 250;
    let retryTimer: ReturnType<typeof setTimeout> | undefined;
    const load = async () => {
      try {
        const u = (await me())?.user ?? null;
        if (cancelled) return;
        setUser(u);
        setLoading(false);
      } catch {
        if (cancelled) return;
        retryTimer = setTimeout(() => void load(), retryDelay);
        retryDelay = Math.min(retryDelay * 2, 2000);
      }
    };
    void load();
    return () => {
      cancelled = true;
      if (retryTimer) clearTimeout(retryTimer);
    };
  }, []);

  return [user, setUser, loading] as const;
}

type UserMenuProps = {
  /** Sesi aktif; null menyembunyikan menu (tamu). */
  user: SessionUser | null;
  /** Tampilkan placeholder sampai sesi selesai diperiksa. */
  loading?: boolean;
};

// UserMenu adalah avatar + dropdown akun bersama untuk header /app, /auth,
// dan /tasks. Logout cukup memanggil API lalu kembali ke /login.
export function UserMenu({ user, loading = false }: UserMenuProps) {
  const [open, setOpen] = useState(false);
  if (loading) {
    return (
      <div
        role="status"
        aria-label={t("auth.form.loading")}
        className="relative flex h-8 w-8 shrink-0 items-center justify-center max-md:!h-7 max-md:!w-7"
      >
        <span
          aria-hidden="true"
          className="h-8 w-8 rounded-full bg-slate-200 max-md:!h-7 max-md:!w-7 dark:bg-slate-800"
        />
      </div>
    );
  }
  if (!user) return null;

  return (
    <div className="relative flex items-center">
      <Avatar
        email={user.email}
        name={user.display_name}
        size={32}
        className="max-md:!h-7 max-md:!w-7 max-md:!text-[12.6px]"
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
      />
      {open && (
        <>
          <div
            className="fixed inset-0 z-[65] cursor-default"
            onClick={() => setOpen(false)}
          />
          <div
            role="menu"
            className="absolute right-0 top-full z-[70] mt-2 w-48 overflow-hidden rounded-none border border-slate-200 bg-white/95 shadow-lg backdrop-blur max-md:!fixed max-md:!right-3 max-md:!top-14 max-md:!mt-0 dark:border-slate-700 dark:bg-slate-900/95"
          >
            <p className="truncate border-b border-slate-100 px-3 py-2 text-xs text-slate-500 dark:border-slate-800 dark:text-slate-400">
              {user.display_name?.trim() || user.email}
            </p>
            <button
              type="button"
              role="menuitem"
              onClick={() => void logoutAndRedirect()}
              className="block w-full px-3 py-2 text-left text-xs font-medium text-slate-700 transition hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
            >
              {t("auth.card.logout")}
            </button>
          </div>
        </>
      )}
    </div>
  );
}

// SessionUserMenu menggabungkan lookup sesi dan dropdown untuk satu slot akun.
export function SessionUserMenu() {
  const [user, , loading] = useCurrentUser();
  return <UserMenu user={user} loading={loading} />;
}
