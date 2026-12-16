import { describe, expect, it } from "vitest";
import { render } from "@testing-library/react";
import { Card } from "./index";

describe("Card", () => {
  it("merender konten dengan gaya card tanpa sudut membulat", () => {
    const { container: view } = render(<Card>Isi kartu</Card>);
    const el = view.firstElementChild as HTMLElement;

    expect(el.className.split(" ")).toEqual(
      expect.arrayContaining(["card", "rounded-none"])
    );
    expect(el.style.borderRadius).toBe("0px");
    expect(el.textContent).toBe("Isi kartu");
  });

  it("menggabungkan className dan meneruskan atribut HTML", () => {
    const { container: view } = render(
      <Card className="custom-class" data-testid="kartu" aria-label="Ringkasan" />
    );
    const el = view.firstElementChild as HTMLElement;

    expect(el.className).toContain("custom-class");
    expect(el.dataset.testid).toBe("kartu");
    expect(el.getAttribute("aria-label")).toBe("Ringkasan");
  });

  it("mendukung elemen semantik lewat prop as", () => {
    const { container: view } = render(<Card as="section" />);

    expect(view.firstElementChild?.tagName).toBe("SECTION");
  });
});
