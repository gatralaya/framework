import { useState, useEffect } from "react";
import { register, login, logout, me } from "./api";

export function AuthPage() {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [user, setUser] = useState<any>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      const u = await me();
      if (!cancelled) setUser(u);
    })();
    return () => { cancelled = true; };
  }, []);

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
      const u = await me();
      setUser(u);
    } catch (err: any) {
      setError(err.message || "Terjadi kesalahan");
    } finally {
      setLoading(false);
    }
  };

  const handleLogout = async () => {
    await logout();
    setUser(null);
  };

  return (
    <div className="max-w-md mx-auto">
      <div className="card">
        <h2 className="text-lg font-bold mb-4">
          {mode === "login" ? "Masuk" : "Daftar"}
        </h2>
        {user ? (
          <>
            <p className="text-slate-600 dark:text-slate-400">
              Login sebagai <strong>{user.email}</strong>
            </p>
            <button
              onClick={handleLogout}
              className="btn btn-primary mt-2"
            >
              Keluar
            </button>
          </>
        ) : (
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
              {error && (
                <p className="text-sm text-red-600 dark:text-red-400">{error}</p>
              )}
              <button className="btn btn-primary w-full" disabled={loading}>
                {loading ? "Memuat…" : mode === "login" ? "Masuk" : "Daftar"}
              </button>
            </form>
            <p className="text-sm text-center mt-3">
              {mode === "login"
                ? "Belum punya akun? "
                : "Sudah punya akun? "}
              <button
                type="button"
                onClick={() => setMode(mode === "login" ? "register" : "login")}
                className="underline underline-offset-4"
              >
                {mode === "login" ? "Daftar di sini" : "Masuk di sini"}
              </button>
            </p>
          </>
        )}
      </div>
    </div>
  );
}
