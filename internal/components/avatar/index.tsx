import type { ButtonHTMLAttributes } from "react";

type AvatarProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  /** Email pengguna; huruf pertamanya dijadikan inisial avatar. */
  email: string;
  /** Ukuran avatar dalam px (default 32 = h-8 w-8). */
  size?: number;
};

// Avatar adalah lingkaran gradient dengan inisial huruf pertama email.
// Berperan sebagai tombol (default type="button") sehingga bisa dipakai
// untuk membuka menu pengguna.
export function Avatar({ email, size = 32, className, ...props }: AvatarProps) {
  return (
    <button
      type="button"
      aria-label={email}
      className={`flex shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-indigo-600 font-bold text-white shadow-md shadow-indigo-500/25 transition hover:brightness-110 ${className ?? ""}`}
      style={{ width: size, height: size, fontSize: size * 0.45 }}
      {...props}
    >
      {email.charAt(0).toUpperCase()}
    </button>
  );
}
