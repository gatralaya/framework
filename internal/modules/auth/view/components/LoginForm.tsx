import { useState } from "react";
import { requestOTP, setup, verifyOTP } from "../api";
import { t } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";

type LoginStep = "identifier" | "setup" | "code";
type Tab = "setup" | "login";

type Contact = { email?: string; phone?: string; username?: string };
type SetupPayload = { username: string; phone: string; email?: string };

type Props = {
  onSuccess: (identifier: string) => void;
  tab?: Tab;
  onTabChange?: (tab: Tab) => void;
};

export { type Tab };

function contactFromIdentifier(identifier: string): Contact {
  const trimmed = identifier.trim();
  if (trimmed.includes("@")) return { email: trimmed };
  if (/^[\d+\s\-()]+$/.test(trimmed)) return { phone: trimmed };
  return { username: trimmed };
}

export function LoginForm({ onSuccess, tab, onTabChange }: Props) {
  const [internalTab, setInternalTab] = useState<Tab>(tab ?? "login");
  const activeTab = onTabChange ? (tab ?? internalTab) : internalTab;
  const switchTab = (next: Tab) => {
    if (onTabChange) onTabChange(next);
    else setInternalTab(next);
    setStep(next === "setup" ? "setup" : "identifier");
    setPendingSetup(null);
    setCodeTarget("");
    setCode("");
    setDevCode("");
    setError("");
  };
  const [step, setStep] = useState<LoginStep>(activeTab === "setup" ? "setup" : "identifier");
  const [identifier, setIdentifier] = useState("");
  const [codeTarget, setCodeTarget] = useState("");
  const [code, setCode] = useState("");
  const [devCode, setDevCode] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [pendingSetup, setPendingSetup] = useState<SetupPayload | null>(null);

  // Setup fields
  const [setupUsername, setSetupUsername] = useState("");
  const [setupPhone, setSetupPhone] = useState("");
  const [setupEmail, setSetupEmail] = useState("");

  const requestCode = async (req: Contact, target: string, nextSetup: SetupPayload | null = null) => {
    setError("");
    setLoading(true);
    try {
      const response = await (nextSetup ? setup(nextSetup) : requestOTP(req));
      setPendingSetup(nextSetup);
      setCodeTarget(target);
      setDevCode(response.dev_code ?? "");
      setCode("");
      setStep("code");
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("auth.form.error"));
    } finally {
      setLoading(false);
    }
  };

  const sendCode = async (e: React.FormEvent) => {
    e.preventDefault();
    const req = contactFromIdentifier(identifier);
    const target = req.email ?? req.phone ?? req.username ?? "";
    await requestCode(req, target);
  };

  const doSetup = async (e: React.FormEvent) => {
    e.preventDefault();
    const payload: SetupPayload = {
      username: setupUsername.trim(),
      phone: setupPhone.trim(),
      email: setupEmail.trim() || undefined,
    };
    await requestCode({}, payload.phone, payload);
  };

  const verifyCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      if (pendingSetup) {
        await verifyOTP({ username: pendingSetup.username, code });
      } else {
        await verifyOTP({ ...contactFromIdentifier(identifier), code });
      }
      onSuccess(pendingSetup ? pendingSetup.username : identifier.trim());
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("auth.form.error"));
    } finally {
      setLoading(false);
    }
  };

  const changeIdentifier = () => {
    setStep(pendingSetup ? "setup" : "identifier");
    setPendingSetup(null);
    setCodeTarget("");
    setCode("");
    setDevCode("");
    setError("");
  };

  const resendCode = () => {
    if (pendingSetup) {
      void requestCode({}, pendingSetup.phone, pendingSetup);
    } else {
      const req = contactFromIdentifier(identifier);
      void requestCode(req, req.email ?? req.phone ?? req.username ?? "");
    }
  };

  if (activeTab === "setup" && step !== "code") {
    return (
      <form onSubmit={doSetup} className="space-y-4">
        <div>
          <label
            htmlFor="setup-username"
            className="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
          >
            {t("auth.form.username")}
          </label>
          <input
            id="setup-username"
            className="input"
            value={setupUsername}
            onChange={(e) => setSetupUsername(e.target.value)}
            type="text"
            autoComplete="username"
            required
            placeholder={t("auth.form.username_ph")}
          />
        </div>
        <div>
          <label
            htmlFor="setup-phone"
            className="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
          >
            {t("auth.form.phone")}
          </label>
          <input
            id="setup-phone"
            className="input"
            value={setupPhone}
            onChange={(e) => setSetupPhone(e.target.value)}
            type="tel"
            autoComplete="tel"
            required
            placeholder={t("auth.form.phone_ph")}
          />
        </div>
        <div>
          <label
            htmlFor="setup-email"
            className="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
          >
            {t("auth.form.email")} <span className="text-slate-400">{t("auth.form.email_optional")}</span>
          </label>
          <input
            id="setup-email"
            className="input"
            value={setupEmail}
            onChange={(e) => setSetupEmail(e.target.value)}
            type="email"
            autoComplete="email"
            placeholder={t("auth.form.email_ph")}
          />
        </div>
        {error && (
          <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
            {error}
          </p>
        )}
        <Button type="submit" className="w-full py-2.5" disabled={loading}>
          {loading ? t("auth.form.loading") : t("auth.form.setup_button")}
        </Button>
        <p className="text-center text-xs text-slate-500 dark:text-slate-400">
          {t("auth.form.have_account")}{" "}
          <Button type="button" variant="bare" onClick={() => switchTab("login")} className="!p-0 !text-xs underline underline-offset-4">
            {t("auth.tabs.login")}
          </Button>
        </p>
      </form>
    );
  }

  if (step === "code") {
    return (
      <div className="space-y-4">
        <div className="text-center">
          <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
            {t("auth.form.code_sent")} <strong>{codeTarget}</strong>
          </h2>
          <p className="mt-1 text-xs text-slate-500 dark:text-slate-400">
            {t("auth.form.code_expiry")}
          </p>
        </div>
        {devCode && (
          <p role="status" className="rounded-lg bg-slate-100 px-3 py-2 text-center text-xs dark:bg-slate-800">
            {t("auth.form.dev_code")} <strong className="font-mono">{devCode}</strong>
          </p>
        )}
        <form onSubmit={verifyCode} className="space-y-4">
          <div>
            <label
              htmlFor="otp-code"
              className="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
            >
              {t("auth.form.code")}
            </label>
            <input
              id="otp-code"
              className="input text-center font-mono tracking-[0.5em]"
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))}
              type="text"
              inputMode="numeric"
              autoComplete="one-time-code"
              required
              minLength={6}
              maxLength={6}
              placeholder="••••••"
              autoFocus
            />
          </div>
          {error && (
            <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
              {error}
            </p>
          )}
          <Button type="submit" className="w-full py-2.5" disabled={loading || code.length !== 6}>
            {loading ? t("auth.form.loading") : t("auth.form.verify")}
          </Button>
        </form>
        <div className="flex items-center justify-center text-xs">
          <Button type="button" variant="bare" onClick={resendCode} disabled={loading} className="text-indigo-600 dark:text-indigo-400">
            {t("auth.form.resend")}
          </Button>
          <Button type="button" variant="bare" onClick={changeIdentifier}>
            {t("auth.form.change_email")}
          </Button>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={sendCode} className="space-y-4">
      <div>
        <label
          htmlFor="login-identifier"
          className="mb-1.5 block text-xs font-medium text-slate-700 dark:text-slate-300"
        >
          {t("auth.form.identifier")}
        </label>
        <input
          id="login-identifier"
          className="input"
          value={identifier}
          onChange={(e) => setIdentifier(e.target.value)}
          type="text"
          autoComplete="username"
          required
          placeholder={t("auth.form.identifier_ph")}
        />
      </div>
      {error && (
        <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950/40 dark:text-red-400">
          {error}
        </p>
      )}
      <Button type="submit" className="w-full py-2.5" disabled={loading}>
        {loading ? t("auth.form.loading") : t("auth.form.send_code")}
      </Button>
      <div className="flex items-center justify-center text-xs">
        <Button type="button" variant="bare" onClick={() => switchTab("setup")} className="!p-0 underline underline-offset-4">
          {t("auth.tabs.setup")}
        </Button>
      </div>
    </form>
  );
}
