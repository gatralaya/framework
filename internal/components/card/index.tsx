import type { HTMLAttributes } from "react";

type CardElement = "div" | "section" | "article";

type CardProps = HTMLAttributes<HTMLElement> & {
  /** Elemen semantik pembungkus; default `div`. */
  as?: CardElement;
};

// Card adalah kontainer bersama tanpa sudut membulat ("no corner").
// Gaya dasar memakai kelas `.card` dari app.css (border, latar, shadow,
// padding). Inline style memastikan radius tetap nol meskipun urutan CSS
// compiled menempatkan `.card` setelah utility `rounded-none`.
export function Card({ as: Tag = "div", className, style, ...props }: CardProps) {
  return (
    <Tag
      className={`card rounded-none${className ? ` ${className}` : ""}`}
      style={{ ...style, borderRadius: 0 }}
      {...props}
    />
  );
}
