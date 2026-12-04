import { describe, expect, it, vi } from "vitest";
import { fireEvent, render } from "@testing-library/react";
import { Button } from "./button";

describe("Button", () => {
  it("memakai varian primary, sudut tajam, dan type button secara default", () => {
    const { container } = render(<Button>Simpan</Button>);
    const el = container.firstElementChild as HTMLButtonElement;

    expect(el.className.split(" ")).toEqual(
      expect.arrayContaining(["btn", "btn-primary", "rounded-none"])
    );
    expect(el.type).toBe("button");
    expect(el.textContent).toBe("Simpan");
  });

  it("mendukung varian secondary dan bare", () => {
    const { container } = render(
      <>
        <Button variant="secondary">Sekunder</Button>
        <Button variant="bare">Bare</Button>
      </>
    );
    const buttons = container.querySelectorAll("button");
    const secondary = buttons[0] as HTMLButtonElement;
    const bare = buttons[1] as HTMLButtonElement;

    expect(secondary.className).toContain("btn");
    expect(secondary.className).not.toContain("btn-primary");
    expect(bare.className).not.toContain("btn");
    expect(bare.className).toContain("rounded-none");
  });

  it("meneruskan className, atribut HTML, dan type submit", () => {
    const onClick = vi.fn();
    const { container } = render(
      <Button
        type="submit"
        className="w-full"
        disabled
        aria-pressed
        onClick={onClick}
      >
        Kirim
      </Button>
    );
    const el = container.firstElementChild as HTMLButtonElement;

    expect(el.type).toBe("submit");
    expect(el.className).toContain("w-full");
    expect(el.hasAttribute("disabled")).toBe(true);
    expect(el.getAttribute("aria-pressed")).toBe("true");

    fireEvent.click(el);
    expect(onClick).not.toHaveBeenCalled();
  });
});
