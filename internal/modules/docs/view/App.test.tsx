import { act, cleanup, renderHook } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it } from "vitest";
import { useActiveHeading, type DocHeading } from "./App";

const headings: DocHeading[] = [
  { id: "what-is-gatra", title: "What is Gatra", level: 2 },
  { id: "core-ideas", title: "Core ideas", level: 2 },
  { id: "whats-next", title: "What's next", level: 2 },
];

const tops: Record<string, number> = {};

function setViewport(scrollY: number, innerHeight: number, scrollHeight: number) {
  Object.defineProperty(window, "scrollY", { configurable: true, value: scrollY });
  Object.defineProperty(window, "innerHeight", { configurable: true, value: innerHeight });
  Object.defineProperty(document.documentElement, "scrollHeight", {
    configurable: true,
    value: scrollHeight,
  });
}

beforeEach(() => {
  document.body.innerHTML = "";
  for (const heading of headings) {
    const el = document.createElement("h2");
    el.id = heading.id;
    el.getBoundingClientRect = () => ({ top: tops[heading.id] ?? 0 }) as DOMRect;
    document.body.appendChild(el);
  }
});

afterEach(() => {
  cleanup();
  document.body.innerHTML = "";
  window.history.replaceState(null, "", "/docs/introduction");
});

describe("useActiveHeading", () => {
  it("tetap mengaktifkan heading dari hash walau halaman mentok di bawah", () => {
    window.history.replaceState(null, "", "/docs/introduction#core-ideas");
    // Halaman pendek: #core-ideas tidak bisa digulir sampai offset 128,
    // sehingga tanpa pin heading terakhir yang akan aktif.
    tops["what-is-gatra"] = 34;
    tops["core-ideas"] = 302;
    tops["whats-next"] = 514;
    setViewport(298, 800, 1098);

    const { result } = renderHook(() => useActiveHeading(headings));

    expect(result.current.activeId).toBe("core-ideas");
  });

  it("mengaktifkan heading pertama saat tanpa hash di posisi atas", () => {
    window.history.replaceState(null, "", "/docs/introduction");
    tops["what-is-gatra"] = 300;
    tops["core-ideas"] = 600;
    tops["whats-next"] = 900;
    setViewport(0, 800, 2000);

    const { result } = renderHook(() => useActiveHeading(headings));

    expect(result.current.activeId).toBe("what-is-gatra");
  });

  it("activate mem-pin heading yang dipilih dari TOC", () => {
    window.history.replaceState(null, "", "/docs/introduction");
    setViewport(0, 800, 2000);
    const { result } = renderHook(() => useActiveHeading(headings));

    act(() => result.current.activate("whats-next"));

    expect(result.current.activeId).toBe("whats-next");
  });

  it("melepas pin setelah pengguna menggulir sendiri", () => {
    window.history.replaceState(null, "", "/docs/introduction#core-ideas");
    tops["what-is-gatra"] = 34;
    tops["core-ideas"] = 302;
    tops["whats-next"] = 514;
    setViewport(298, 800, 1098);

    const { result } = renderHook(() => useActiveHeading(headings));
    expect(result.current.activeId).toBe("core-ideas");

    act(() => {
      window.dispatchEvent(new Event("wheel"));
    });

    expect(result.current.activeId).toBe("whats-next");
  });
});
