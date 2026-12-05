import { useState } from "react";
import { login, register } from "../api";
import { t } from "../../../../modules/index/view/i18n";
import { Button } from "../../../../components/button";

type Props = {
  onSuccess: (email: string) => void;
  allowRegister?: boolean;
};

export function LoginForm({ onSuccess, allowRegister = true }: Props) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handle = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      if (mode === "login") {
        await login(email, password);
      } else {
        await register(email, password);
      }
      onSuccess(email);
    } catch (err: any) {
      setError(err.message || t("auth.form.error"));
    } finally {
      setLoading(false);
    }
  };

  return (
    <>
      <form onSubmit={handle} className="space-y-4">
        <div>
          <label
            htmlFor="email"
            className="mb-1.5 block text-sm font-medium text-slate-700 dark:text-slate-300"
          >
            {t("auth.form.email")}
          </label>
          <input
            id="email"
            className="input"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            type="email"
            required
            placeholder={t("auth.form.email_ph")}
          />
        </div>
        <div>
          <label
            htmlFor="password"
            className="mb-1.5 block text-sm font-medium text-slate-700 dark:text-slate-300"
          >
            {t("auth.form.password")}
          </label>
          <input
            id="password"
            className="input"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            type="password"
            required
            placeholder="••••••••"
          />
        </div>
        {error && (
          <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-600 dark:bg-red-950/40 dark:text-red-400">
            {error}
          </p>
        )}
        <Button
          type="submit"
          className="w-full py-2.5"
          disabled={loading}
        >
          {loading
            ? t("auth.form.loading")
            : mode === "login"
              ? t("auth.form.submit_login")
              : t("auth.form.submit_register")}
        </Button>
      </form>
      {allowRegister && (
        <p className="mt-5 text-center text-sm text-slate-600 dark:text-slate-400">
          {mode === "login"
            ? t("auth.form.no_account")
            : t("auth.form.has_account")}
          <Button
            variant="bare"
            onClick={() => setMode(mode === "login" ? "register" : "login")}
            className="font-medium text-indigo-600 underline underline-offset-4 hover:text-indigo-500 dark:text-indigo-400"
          >
            {mode === "login"
              ? t("auth.form.to_register")
              : t("auth.form.to_login")}
          </Button>
        </p>
      )}
    </>
  );
}
