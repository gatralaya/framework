import type { ButtonHTMLAttributes } from "react";

type AvatarProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  /** Email pengguna; dipakai sebagai cadangan inisial avatar. */
  email: string;
  /** Nama tampilan; dipakai untuk inisial avatar bila ada. */
  name?: string;
  /** Ukuran avatar dalam px (default 32 = h-8 w-8). */
  size?: number;
};

// Avatar adalah lingkaran gradient dengan inisial huruf pertama email.
// Berperan sebagai tombol (default type="button") sehingga bisa dipakai
// untuk membuka menu pengguna.
export function Avatar({ email, name, size = 32, className, ...props }: AvatarProps) {
  const label = (name && name.trim()) || email;
  return (
    <button
      type="button"
      aria-label={label}
      className={`flex shrink-0 items-center justify-center rounded-full bg-gradient-to-br from-sky-500 to-indigo-600 font-bold leading-none text-white shadow-md shadow-indigo-500/25 transition hover:brightness-110 ${className ?? ""}`}
      style={{ width: size, height: size, fontSize: size * 0.45 }}
      {...props}
    >
      <span style={{ display: "inline-block", transform: "translateY(0.05em)", lineHeight: 1 }}>
        {label.charAt(0).toUpperCase()}
      </span>
    </button>
  );
}
