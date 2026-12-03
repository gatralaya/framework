import { useState } from "react";
import { login, register } from "../app/api";

type Props = {
  onSuccess: (email: string) => void;
};

export function LoginForm({ onSuccess }: Props) {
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
      setError(err.message || "Terjadi kesalahan");
    } finally {
      setLoading(false);
    }
  };

  return (
    <>
      <form onSubmit={handle} className="space-y-3">
        <label className="block text-sm font-medium">Email</label>
        <input
          className="input"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          type="email"
          required
        />
        <label className="block text-sm font-medium">Kata sandi</label>
        <input
          className="input"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          type="password"
          required
        />
        {error && <p className="text-sm text-red-600 dark:text-red-400">{error}</p>}
        <button className="btn btn-primary w-full" disabled={loading}>
          {loading ? "Memuat…" : mode === "login" ? "Masuk" : "Daftar"}
        </button>
      </form>
      <p className="text-sm text-center mt-3">
        {mode === "login" ? "Belum punya akun? " : "Sudah punya akun? "}
        <button
          type="button"
          onClick={() => setMode(mode === "login" ? "register" : "login")}
          className="underline underline-offset-4"
        >
          {mode === "login" ? "Daftar di sini" : "Masuk di sini"}
        </button>
      </p>
    </>
  );
}
