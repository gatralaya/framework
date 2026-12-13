import type { CSSProperties, ReactNode } from "react";

type IconProps = {
  className?: string;
  style?: CSSProperties;
  "aria-hidden"?: boolean | "true" | "false";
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

export function BrandIcon({
  src,
  className = "h-5 w-5 shrink-0",
}: {
  src: string;
  className?: string;
}) {
  const maskImage = `url("${src}")`;
  return (
    <span
      className={`inline-block ${className}`}
      aria-hidden="true"
      style={{
        backgroundColor: "currentColor",
        maskImage,
        WebkitMaskImage: maskImage,
        maskRepeat: "no-repeat",
        WebkitMaskRepeat: "no-repeat",
        maskPosition: "center",
        WebkitMaskPosition: "center",
        maskSize: "contain",
        WebkitMaskSize: "contain",
      }}
    />
  );
}

// StrokeIcon adalah dasar ikon garis 24x24 yang mewarisi warna teks dan
// disembunyikan dari pembaca layar (label teks di sebelahnya sudah jelas).
function StrokeIcon({
  className = "h-4 w-4 shrink-0",
  style,
  children,
}: IconProps & { children: ReactNode }) {
  return (
    <svg
      viewBox="0 0 24 24"
      className={className}
      fill="none"
      stroke="currentColor"
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      style={style}
    >
      {children}
    </svg>
  );
}

// DashboardIcon: empat panel ringkas, mewakili halaman dasbor.
export function DashboardIcon(props: IconProps) {
  return (
    <StrokeIcon {...props}>
      <rect x="3" y="3" width="7" height="9" rx="1" />
      <rect x="14" y="3" width="7" height="5" rx="1" />
      <rect x="14" y="12" width="7" height="9" rx="1" />
      <rect x="3" y="16" width="7" height="5" rx="1" />
    </StrokeIcon>
  );
}

// AuthIcon: gembok, mewakili autentikasi/akun.
export function AuthIcon(props: IconProps) {
  return (
    <StrokeIcon {...props}>
      <rect x="4" y="10" width="16" height="11" rx="2" />
      <path d="M8 10V7a4 4 0 0 1 8 0v3" />
      <circle cx="12" cy="15" r="1" />
    </StrokeIcon>
  );
}

// TasksIcon: daftar dengan centang, mewakili tugas.
export function TasksIcon(props: IconProps) {
  return (
    <StrokeIcon {...props}>
      <path d="M9 6h11" />
      <path d="M9 12h11" />
      <path d="M9 18h11" />
      <path d="m3 6 1.5 1.5L7 5" />
      <path d="m3 12 1.5 1.5L7 11" />
      <path d="m3 18 1.5 1.5L7 17" />
    </StrokeIcon>
  );
}

// LinkIcon adalah ikon cadangan untuk modul baru yang belum punya ikon khusus.
export function LinkIcon(props: IconProps) {
  return (
    <StrokeIcon {...props}>
      <path d="M10 13a5 5 0 0 0 7.07 0l2.12-2.12a5 5 0 0 0-7.07-7.07L11 5" />
      <path d="M14 11a5 5 0 0 0-7.07 0L4.8 13.12a5 5 0 0 0 7.07 7.07L13 19" />
    </StrokeIcon>
  );
}

// SunIcon menandai tema terang (aksi beralih ke terang saat aktif gelap).
export function SunIcon(props: IconProps) {
  return (
    <StrokeIcon {...props}>
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2" />
      <path d="M12 20v2" />
      <path d="m4.93 4.93 1.41 1.41" />
      <path d="m17.66 17.66 1.41 1.41" />
      <path d="M2 12h2" />
      <path d="M20 12h2" />
      <path d="m4.93 19.07 1.41-1.41" />
      <path d="m17.66 6.34 1.41-1.41" />
    </StrokeIcon>
  );
}

// MoonIcon menandai tema gelap.
export function MoonIcon(props: IconProps) {
  return (
    <StrokeIcon {...props}>
      <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
    </StrokeIcon>
  );
}
