import type { ButtonHTMLAttributes } from "react";

type ButtonVariant = "primary" | "secondary" | "bare";

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  /** `primary`/`secondary` memakai primitif .btn; `bare` untuk tombol kustom. */
  variant?: ButtonVariant;
};

const VARIANTS: Record<ButtonVariant, string> = {
  primary: "btn btn-primary",
  secondary: "btn",
  bare: "cursor-pointer",
};

// Varian primary/secondary me-reuse `.btn` dari app.css; `bare` hanya
// menyiapkan kursor untuk gaya kustomnya sendiri. Default type="button" agar
// tidak tak sengaja men-submit form; tombol submit harus memasang type="submit".
export function Button({
  variant = "primary",
  className,
  type = "button",
  ...props
}: ButtonProps) {
  return (
    <button
      type={type}
      className={`${VARIANTS[variant]} rounded${className ? ` ${className}` : ""}`}
      {...props}
    />
  );
}
