import { describe, expect, it } from "vitest";
import { render } from "@testing-library/react";
import { BrandIcon, LogoIcon } from "./index";

const LOGO_PATH =
  "M100 0h600v100h100v500h-100v100h-600v-100h-100v-500h100z M200 200h600v100h-500v100h300v100h-400z";

describe("LogoIcon", () => {
  it("merender mark logo Gatralaya dan mewarisi warna teks", () => {
    const { container } = render(<LogoIcon />);
    const svg = container.querySelector("svg") as SVGElement;
    const path = svg.querySelector("path") as SVGPathElement;

    expect(svg.getAttribute("viewBox")).toBe("0 0 800 700");
    expect(svg.getAttribute("fill")).toBe("currentColor");
    expect(svg.getAttribute("aria-hidden")).toBe("true");
    expect(path.getAttribute("d")).toBe(LOGO_PATH);
    expect(svg.className.baseVal).toContain("h-5");
    expect(svg.className.baseVal).toContain("w-5");
  });

  it("meneruskan className dan style dari pemakai", () => {
    const { container } = render(
      <LogoIcon className="h-8 w-8" style={{ opacity: 0.5 }} />
    );
    const svg = container.querySelector("svg") as SVGElement;

    expect(svg.className.baseVal).toContain("h-8");
    expect(svg.className.baseVal).toContain("w-8");
    expect(svg.getAttribute("style")).toContain("opacity");
  });
});

describe("BrandIcon", () => {
  it("mewarnai ikon eksternal memakai currentColor parent", () => {
    const { container } = render(
      <BrandIcon src="/static/favicon.svg" className="h-8 w-8" />,
    );
    const icon = container.querySelector("span");

    expect(icon?.getAttribute("aria-hidden")).toBe("true");
    expect(icon?.getAttribute("style")).toContain("background-color: currentcolor");
    expect(icon?.getAttribute("style")).toContain(
      'mask-image: url("/static/favicon.svg")',
    );
  });
});
