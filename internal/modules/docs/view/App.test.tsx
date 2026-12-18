import {
  act,
  cleanup,
  fireEvent,
  render,
  renderHook,
  waitFor,
  within,
} from "@testing-library/react";
import mermaid from "mermaid";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DocsPage, useActiveHeading, type DocHeading, type DocPage } from "./App";
import { THEME_EVENT } from "../../app/view/shell";

vi.mock("mermaid", () => ({
  default: {
    initialize: vi.fn(),
    render: vi.fn().mockResolvedValue({ svg: "<svg></svg>" }),
  },
}));

const headings: DocHeading[] = [
  { id: "what-is-gatra", title: "What is Gatra Framework", level: 2 },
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
  vi.clearAllMocks();
  document.documentElement.classList.remove("dark");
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
  document.documentElement.classList.remove("dark");
  window.history.replaceState(null, "", "/docs/id/introduction");
});

describe("useActiveHeading", () => {
  it("tetap mengaktifkan heading dari hash walau halaman mentok di bawah", () => {
    window.history.replaceState(null, "", "/docs/id/introduction#core-ideas");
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
    window.history.replaceState(null, "", "/docs/id/introduction");
    tops["what-is-gatra"] = 300;
    tops["core-ideas"] = 600;
    tops["whats-next"] = 900;
    setViewport(0, 800, 2000);

    const { result } = renderHook(() => useActiveHeading(headings));

    expect(result.current.activeId).toBe("what-is-gatra");
  });

  it("activate mem-pin heading yang dipilih dari TOC", () => {
    window.history.replaceState(null, "", "/docs/id/introduction");
    setViewport(0, 800, 2000);
    const { result } = renderHook(() => useActiveHeading(headings));

    act(() => result.current.activate("whats-next"));

    expect(result.current.activeId).toBe("whats-next");
  });

  it("melepas pin setelah pengguna menggulir sendiri", () => {
    window.history.replaceState(null, "", "/docs/id/introduction#core-ideas");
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

describe("Mermaid diagrams", () => {
  it("renders Mermaid code fences as diagrams", async () => {
    const page: DocPage = {
      slug: "review",
      title: "Review arsitektur Gatra Framework",
      description: "",
      section: "Review",
      html: '<pre><code class="language-mermaid">flowchart TD\n  A --&gt; B</code></pre>',
      headings: [],
    };

    const { container } = render(
      <DocsPage lang="id" sections={[]} page={page} />,
    );
    const diagram = container.querySelector<HTMLElement>(".docs-prose .mermaid");
    const reservedHeight = diagram?.style.minHeight ?? "";

    expect(container.querySelector(".mermaid-loader")?.getAttribute("role")).toBe("status");
    expect(diagram?.textContent).not.toContain("flowchart");
    expect(reservedHeight).not.toBe("");
    await waitFor(() => expect(mermaid.render).toHaveBeenCalled());
    expect(mermaid.initialize).toHaveBeenLastCalledWith(
      expect.objectContaining({ theme: "neutral" }),
    );
    expect(diagram?.classList.contains("is-loading")).toBe(false);
    expect(diagram?.querySelector("svg")).not.toBeNull();
    expect(diagram?.style.minHeight).toBe(reservedHeight);

    act(() => {
      document.documentElement.classList.add("dark");
      window.dispatchEvent(new Event(THEME_EVENT));
    });
    await waitFor(() => expect(mermaid.render).toHaveBeenCalledTimes(2));
    expect(mermaid.initialize).toHaveBeenLastCalledWith(
      expect.objectContaining({ theme: "dark" }),
    );
    expect(diagram?.classList.contains("is-loading")).toBe(false);

    act(() => {
      document.documentElement.classList.remove("dark");
      window.dispatchEvent(new Event(THEME_EVENT));
    });
    await waitFor(() => expect(mermaid.render).toHaveBeenCalledTimes(3));
    expect(mermaid.initialize).toHaveBeenLastCalledWith(
      expect.objectContaining({ theme: "neutral" }),
    );
  });
});

describe("docs navigation", () => {
  it("searches documentation and clears the query", async () => {
    const page: DocPage = {
      slug: "introduction",
      title: "Introduction",
      description: "",
      section: "Getting started",
      html: "<p>Gatra Framework</p>",
      headings: [],
    };
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        results: [
          {
            slug: "tasks-module",
            title: "Tasks Module",
            description: "Task workflow",
            section: "Features",
            href: "/docs/en/tasks-module",
          },
        ],
      }),
    });
    vi.stubGlobal("fetch", fetchMock);
    window.history.replaceState(null, "", "/docs/en/introduction");

    const { container } = render(
      <DocsPage lang="en" sections={[]} page={page} />,
    );

    const nav = container.querySelector<HTMLElement>("#docs-sidebar");
    if (!nav) throw new Error("Docs navigation was not rendered");
    const navSearch = nav.querySelector('[role="search"]');
    const headerSearch = container.querySelector('header [role="search"]');
    expect(navSearch?.parentElement?.className).toContain("lg:hidden");
    const headerSearchClasses = headerSearch?.parentElement?.className.split(/\s+/) ?? [];
    expect(headerSearchClasses).toContain("hidden");
    expect(headerSearchClasses).toContain("lg:block");

    const { getByRole, getByText, queryByText } = within(nav);
    const search = getByRole("searchbox");
    fireEvent.change(search, { target: { value: "tasks" } });

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "/api/docs/en/search?q=tasks",
        expect.objectContaining({ credentials: "include", signal: expect.any(AbortSignal) }),
      );
      expect(getByText("Tasks Module")).toBeTruthy();
    });
    expect(window.location.search).toBe("?q=tasks");

    fireEvent.click(getByRole("button", { name: /Clear search|Hapus pencarian/ }));
    expect((search as HTMLInputElement).value).toBe("");
    expect(queryByText("Tasks Module")).toBeNull();
  });

  it("updates the page and URL without a full reload", async () => {
    const lang = "id" as const;
    const firstPage: DocPage = {
      slug: "first",
      title: "First page",
      description: "",
      section: "Guide",
      html: "<p>First content</p>",
      headings: [],
    };
    const nextPage: DocPage = {
      slug: "next",
      title: "Next page",
      description: "",
      section: "Guide",
      html: '<h2 id="next-heading">Next content</h2>',
      headings: [{ id: "next-heading", title: "Next content", level: 2 }],
    };
    const sections = [
      {
        key: "guide",
        title: "Guide",
        items: [
          {
            slug: "next",
            title: "Next page",
            description: "",
            href: `/docs/${lang}/next`,
          },
        ],
      },
    ];
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ current: nextPage }),
    });
    const description = document.createElement("meta");
    description.name = "description";
    const canonical = document.createElement("link");
    canonical.rel = "canonical";
    const idAlternate = document.createElement("link");
    idAlternate.rel = "alternate";
    idAlternate.hreflang = "id";
    const enAlternate = document.createElement("link");
    enAlternate.rel = "alternate";
    enAlternate.hreflang = "en";
    const defaultAlternate = document.createElement("link");
    defaultAlternate.rel = "alternate";
    defaultAlternate.hreflang = "x-default";
    document.head.append(
      description,
      canonical,
      idAlternate,
      enAlternate,
      defaultAlternate,
    );
    vi.stubGlobal("fetch", fetchMock);
    vi.spyOn(window, "scrollTo").mockImplementation(() => {});
    window.history.replaceState(null, "", `/docs/${lang}/first`);

    const { container, getByRole } = render(
      <DocsPage lang={lang} sections={sections} page={firstPage} />,
    );

    fireEvent.click(getByRole("link", { name: "Next page" }));

    await waitFor(() => {
      expect(getByRole("heading", { name: "Next page" }).textContent).toBe(
        "Next page",
      );
    });
    expect(fetchMock).toHaveBeenCalledWith(
      `/api/docs/${lang}/next`,
      expect.objectContaining({ signal: expect.any(AbortSignal) }),
    );
    expect(window.location.pathname).toBe(`/docs/${lang}/next`);
    expect(container.querySelector('a[aria-current="page"]')?.textContent).toBe(
      "Next page",
    );
    expect(container.querySelector('a[href="#next-heading"]')?.textContent).toBe(
      "Next content",
    );
    expect(description.content).toBe(nextPage.description);
    expect(canonical.getAttribute("href")).toBe(`/docs/${lang}/next`);
    expect(idAlternate.getAttribute("href")).toBe("/docs/id/next");
    expect(enAlternate.getAttribute("href")).toBe("/docs/en/next");
    expect(defaultAlternate.getAttribute("href")).toBe("/docs/id/next");

    fetchMock.mockResolvedValueOnce({
      ok: true,
      json: async () => ({ current: firstPage }),
    });
    window.history.pushState(null, "", `/docs/${lang}/first`);
    act(() => window.dispatchEvent(new PopStateEvent("popstate")));

    await waitFor(() => {
      expect(getByRole("heading", { name: "First page" }).textContent).toBe(
        "First page",
      );
    });
    expect(window.location.pathname).toBe(`/docs/${lang}/first`);
  });

  it("loads an English page through the localized API route", async () => {
    const firstPage: DocPage = {
      slug: "first",
      title: "First page",
      description: "",
      section: "Guide",
      html: "<p>First content</p>",
      headings: [],
    };
    const nextPage: DocPage = {
      ...firstPage,
      slug: "next",
      title: "Next page",
      html: "<p>Next content</p>",
    };
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ current: nextPage }),
    });
    vi.stubGlobal("fetch", fetchMock);
    vi.spyOn(window, "scrollTo").mockImplementation(() => {});
    window.history.replaceState(null, "", "/docs/en/first");

    const { getByRole } = render(
      <DocsPage
        lang="en"
        page={firstPage}
        sections={[
          {
            key: "guide",
            title: "Guide",
            items: [
              {
                slug: "next",
                title: "Next page",
                description: "",
                href: "/docs/en/next",
              },
            ],
          },
        ]}
      />,
    );

    fireEvent.click(getByRole("link", { name: "Next page" }));

    await waitFor(() => {
      expect(getByRole("heading", { name: "Next page" })).toBeTruthy();
    });
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/docs/en/next",
      expect.objectContaining({ signal: expect.any(AbortSignal) }),
    );
    expect(window.location.pathname).toBe("/docs/en/next");
  });
});
