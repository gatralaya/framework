import { useState, useEffect } from "react";
import { logout, me } from "./api";
import { LoginForm } from "../components/LoginForm";

export function AuthPage() {
  const [user, setUser] = useState<any>(null);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const u = await me();
        if (!cancelled) setUser(u);
      } catch {
        // tamu: biarkan form tampil
      }
    })();
    return () => {
      cancelled = true;
    };
  }, []);

  const handleLogout = async () => {
    await logout();
    setUser(null);
  };

  return (
    <div className="max-w-md mx-auto">
      <div className="card">
        <h2 className="text-lg font-bold mb-4">{user ? "Akun" : "Masuk"}</h2>
        {user ? (
          <>
            <p className="text-slate-600 dark:text-slate-400">
              Login sebagai <strong>{user.email}</strong>
            </p>
            <button onClick={handleLogout} className="btn btn-primary mt-2">
              Keluar
            </button>
          </>
        ) : (
          <LoginForm onSuccess={async () => setUser(await me())} />
        )}
      </div>
    </div>
  );
}
