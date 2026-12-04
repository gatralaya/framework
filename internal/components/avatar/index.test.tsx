import { describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen } from "@testing-library/react";
import { Avatar } from "./index";

describe("Avatar", () => {
  it("menampilkan inisial huruf pertama email yang di-uppercase", () => {
    render(<Avatar email="budi@example.com" />);
    const el = screen.getByRole("button", { name: "budi@example.com" });
    expect(el.textContent).toBe("B");
  });

  it("meneruskan onClick dan atribut lain ke tombol", () => {
    const onClick = vi.fn();
    render(<Avatar email="a@b.c" onClick={onClick} aria-haspopup="menu" />);
    const el = screen.getByRole("button", { name: "a@b.c" });
    expect(el.getAttribute("aria-haspopup")).toBe("menu");
    fireEvent.click(el);
    expect(onClick).toHaveBeenCalledTimes(1);
  });

  it("memakai ukuran kustom lewat prop size", () => {
    render(<Avatar email="a@b.c" size={48} />);
    const el = screen.getByRole("button", { name: "a@b.c" });
    expect(el.style.width).toBe("48px");
    expect(el.style.height).toBe("48px");
  });
});
