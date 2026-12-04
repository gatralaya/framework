import type { CSSProperties } from "react";

type IconProps = {
  className?: string;
  style?: CSSProperties;
};

// Ikon bersama. Mark logo memakai path yang sama dengan logo Gatralaya dan
// mewarisi warna teks lewat currentColor, jadi tetap terbaca di tema terang
// maupun gelap.
export function LogoIcon({ className = "h-5 w-5 shrink-0", style }: IconProps) {
  return (
    <svg
      viewBox="0 0 800 700"
      className={className}
      fill="currentColor"
      aria-hidden="true"
      style={style}
    >
      <path
        fillRule="evenodd"
        d="M100 0h600v100h100v500h-100v100h-600v-100h-100v-500h100z M200 200h600v100h-500v100h300v100h-400z"
      />
    </svg>
  );
}
