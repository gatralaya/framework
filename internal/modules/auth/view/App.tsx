import { logout, me, type AuthUser } from "./api";
import { t } from "../../../modules/app/view/i18n";
import { Avatar } from "../../../components/avatar";
import { Button } from "../../../components/button";
import { Card } from "../../../components/card";
import { LogoIcon } from "../../../components/icons";
import { LoginForm, type LoginStep, type Tab } from "./components/LoginForm";
import { useState } from "react";

function loginDestination() {
  if (typeof window === "undefined") return "/app";
  const next = new URLSearchParams(window.location.search).get("next") ?? "";
  if (!next.startsWith("/") || next.startsWith("//")) return "/app";
  return next;
}

function AccountSwitch({ tab, onTabChange }: { tab: Tab; onTabChange: (tab: Tab) => void }) {
  return tab === "setup" ? (
    <p className="mt-3 text-center text-xs text-slate-500 dark:text-slate-400">
      {t("auth.form.have_account")}{" "}
      <Button type="button" variant="bare" onClick={() => onTabChange("login")} className="!p-0 !text-xs underline underline-offset-4">
        {t("auth.tabs.login")}
      </Button>
    </p>
  ) : (
    <p className="mt-3 text-center text-xs text-slate-500 dark:text-slate-400">
      <Button type="button" variant="bare" onClick={() => onTabChange("setup")} className="!p-0 !text-xs underline underline-offset-4">
        {t("auth.tabs.setup")}
      </Button>
    </p>
  );
}

export function LoginPage() {
  const [tab, setTab] = useState<Tab>("login");
  const [step, setStep] = useState<LoginStep>("identifier");
  return (
    <main className="flex min-h-dvh items-center justify-center bg-slate-50 px-6 py-10 dark:bg-slate-950">
      <div className="w-full max-w-md">
        <a href="/" aria-label="Gatra Framework" className="mx-auto mb-3 block w-fit text-slate-900 dark:text-white">
          <LogoIcon className="h-8 w-8" />
        </a>
        <div className="mb-6 text-center">
          <h1 className="text-xl font-semibold tracking-tight">
            {tab === "setup" ? t("auth.form.setup_title") : t("auth.card.login_title")}
          </h1>
          <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
            {tab === "setup" ? t("auth.form.setup_sub") : t("auth.card.login_sub")}
          </p>
        </div>
        <Card>
          <LoginForm
            tab={tab}
            onTabChange={setTab}
            onStepChange={setStep}
            onSuccess={() => window.location.replace(loginDestination())}
          />
        </Card>
        {step !== "code" && <AccountSwitch tab={tab} onTabChange={setTab} />}
      </div>
    </main>
  );
}

type Props = {
  user: AuthUser | null;
  loading: boolean;
  /** Memberi tahu induk (tab /app) saat status login berubah. */
  onUserChange?: (user: AuthUser | null) => void;
  /** Sembunyikan tombol logout bila induk menyediakannya (mis. /app). */
  showLogout?: boolean;
};

export function AuthPage({ user, loading, onUserChange, showLogout = true }: Props) {
  const [tab, setTab] = useState<Tab>("login");
  const [step, setStep] = useState<LoginStep>("identifier");
  const handleLogout = async () => {
    await logout();
    onUserChange?.(null);
  };

  return (
    <div className="mx-auto w-full max-w-md">
      {loading ? (
        <Card
          role="status"
          aria-label={t("auth.form.loading")}
          aria-busy="true"
        >
          <div className="mb-6 animate-pulse text-center">
            <div className="mx-auto mb-2 h-6 w-24 rounded-none bg-slate-200 dark:bg-slate-800"></div>
            <div className="mx-auto h-4 w-48 rounded-none bg-slate-200 dark:bg-slate-800"></div>
          </div>
          <div className="animate-pulse space-y-4">
            <div>
              <div className="mb-1.5 h-4 w-16 rounded-none bg-slate-200 dark:bg-slate-800"></div>
              <div className="h-10 w-full rounded bg-slate-200 dark:bg-slate-800"></div>
            </div>
            <div className="h-10 w-full rounded bg-slate-200 dark:bg-slate-800"></div>
          </div>
        </Card>
      ) : (
        <>
          <Card>
            {user ? (
              <div className="text-center">
                <Avatar email={user.email} name={user.display_name?.trim() || user.email} size={48} className="mx-auto h-12 w-12 flex items-center justify-center text-lg font-bold text-white shadow-lg shadow-indigo-500/25" />
                <h2 className="mt-4 text-xl font-semibold tracking-tight">
                  {t("auth.card.account_title")}
                </h2>
                <p className="mt-1 text-sm text-slate-600 dark:text-slate-400">
                  {t("auth.card.account_as")}{" "}
                  <strong className="font-medium text-slate-900 dark:text-slate-100">
                    {user.username?.trim() || user.display_name?.trim() || user.email}
                  </strong>
                </p>
                {showLogout && (
                  <Button onClick={handleLogout} className="mt-6 w-full py-2.5">
                    {t("auth.card.logout")}
                  </Button>
                )}
              </div>
            ) : (
              <>
                <div className="mb-6 text-center">
                  <h2 className="text-xl font-semibold tracking-tight">
                    {t("auth.card.login_title")}
                  </h2>
                  <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                    {t("auth.card.login_sub")}
                  </p>
                </div>
                <LoginForm
                  tab={tab}
                  onTabChange={setTab}
                  onStepChange={setStep}
                  onSuccess={async () => {
                    const u = (await me())?.user ?? null;
                    onUserChange?.(u);
                  }}
                />
              </>
            )}
          </Card>
          {!user && step !== "code" && <AccountSwitch tab={tab} onTabChange={setTab} />}
        </>
      )}
    </div>
  );
}
