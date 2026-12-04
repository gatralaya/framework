import type { HTMLAttributes } from "react";

type CardElement = "div" | "section" | "article";

type CardProps = HTMLAttributes<HTMLElement> & {
  /** Elemen semantik pembungkus; default `div`. */
  as?: CardElement;
};

// Card adalah kontainer bersama tanpa sudut membulat ("no corner").
// Gaya dasar memakai kelas `.card` dari app.css (border, latar, shadow,
// padding). `rounded-none` berada di layer utilities sehingga menimpa
// `rounded-2xl` milik `.card` tanpa menduplikasi deklarasinya.
export function Card({ as: Tag = "div", className, ...props }: CardProps) {
  return (
    <Tag
      className={`card rounded-none${className ? ` ${className}` : ""}`}
      {...props}
    />
  );
}
