import type { HTMLAttributes } from "react";

type CardElement = "div" | "section" | "article";

type CardProps = HTMLAttributes<HTMLElement> & {
  /** Elemen semantik pembungkus; default `div`. */
  as?: CardElement;
};

// Inline style menjaga radius kecil tetap berlaku apa pun urutan CSS.
export function Card({ as: Tag = "div", className, style, ...props }: CardProps) {
  return (
    <Tag
      className={`card rounded${className ? ` ${className}` : ""}`}
      style={{ ...style, borderRadius: "4px" }}
      {...props}
    />
  );
}
