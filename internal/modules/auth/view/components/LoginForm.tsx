import { useState } from "react";
import { requestOTP, verifyOTP } from "../api";
import { t } from "../../../../modules/app/view/i18n";
import { Button } from "../../../../components/button";

type Props = {
  onSuccess: (email: string) => void;
};

export function LoginForm({ onSuccess }: Props) {
  const [identifier, setIdentifier] = useState("");
  const [code, setCode] = useState("");
  const [step, setStep] = useState<"email" | "code">("email");
  const [devCode, setDevCode] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const requestCode = async () => {
    setError("");
    setLoading(true);
    try {
      const response = await requestOTP(identifier);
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
    await requestCode();
  };

  const verifyCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      await verifyOTP(identifier, code);
      onSuccess(identifier);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : t("auth.form.error"));
    } finally {
      setLoading(false);
    }
  };

  const changeEmail = () => {
    setStep("email");
    setCode("");
    setDevCode("");
    setError("");
  };

  if (step === "code") {
    return (
      <div className="space-y-4">
        <p className="text-center text-sm text-slate-600 dark:text-slate-400">
          {t("auth.form.code_sent")} <strong>{identifier}</strong>
        </p>
        <p className="text-center text-xs text-slate-500 dark:text-slate-400">
          {t("auth.form.code_expiry")}
        </p>
        {devCode && (
          <p role="status" className="rounded-lg bg-slate-100 px-3 py-2 text-center text-sm dark:bg-slate-800">
            {t("auth.form.dev_code")} <strong className="font-mono">{devCode}</strong>
          </p>
        )}
        <form onSubmit={verifyCode} className="space-y-4">
          <div>
            <label
              htmlFor="otp-code"
              className="mb-1.5 block text-sm font-medium text-slate-700 dark:text-slate-300"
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
            <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
              {error}
            </p>
          )}
          <Button type="submit" className="w-full py-2.5" disabled={loading || code.length !== 6}>
            {loading ? t("auth.form.loading") : t("auth.form.verify")}
          </Button>
        </form>
        <div className="flex items-center justify-between text-sm">
          <Button type="button" variant="bare" onClick={requestCode} disabled={loading} className="text-indigo-600 dark:text-indigo-400">
            {t("auth.form.resend")}
          </Button>
          <Button type="button" variant="bare" onClick={changeEmail}>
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
          htmlFor="email"
          className="mb-1.5 block text-sm font-medium text-slate-700 dark:text-slate-300"
        >
                        {t("auth.form.identifier")}
        </label>
        <input
          id="email"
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
        <p role="alert" className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
          {error}
        </p>
      )}
      <Button type="submit" className="w-full py-2.5" disabled={loading}>
        {loading ? t("auth.form.loading") : t("auth.form.send_code")}
      </Button>
    </form>
  );
}
