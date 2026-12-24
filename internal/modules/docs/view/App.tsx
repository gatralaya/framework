import {
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type MouseEvent as ReactMouseEvent,
} from "react";
import { t, type Lang } from "../../app/view/i18n";
import {
  LangSwitch,
  THEME_EVENT,
  ThemeSwitch,
  readBrand,
} from "../../app/view/shell";
import { BrandIcon, LogoIcon } from "../../../components/icons";

export type DocItem = {
  slug: string;
  title: string;
  description: string;
  href: string;
};

export type DocSection = {
  key: string;
  title: string;
  items: DocItem[];
};

export type DocSearchResult = {
  slug: string;
  title: string;
  description: string;
  section: string;
  href: string;
};

export type DocHeading = {
  id: string;
  title: string;
  level: number;
};

export type DocPage = {
  slug: string;
  title: string;
  description: string;
  section: string;
  html: string;
  headings: DocHeading[];
  prev?: DocItem | null;
  next?: DocItem | null;
};

type Props = {
  lang: Lang;
  sections: DocSection[];
  page: DocPage;
};

function handleDocLinkClick(
  event: ReactMouseEvent<HTMLAnchorElement>,
  onNavigate: (href: string) => void,
): void {
  if (
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey ||
    event.currentTarget.target === "_blank" ||
    event.currentTarget.hasAttribute("download")
  ) {
    return;
  }

  const target = new URL(event.currentTarget.href);
  if (
    target.origin !== window.location.origin ||
    !/^\/docs\/(?:id|en)\/[^/]+$/.test(target.pathname)
  ) {
    return;
  }

  event.preventDefault();
  onNavigate(`${target.pathname}${target.search}${target.hash}`);
}

function DocsSearch({
  placement,
  lang,
  query,
  onQueryChange,
  results,
  searching,
  activeSlug,
  onNavigate,
}: {
  placement: "header" | "navigation";
  lang: Lang;
  query: string;
  onQueryChange: (query: string) => void;
  results: DocSearchResult[];
  searching: boolean;
  activeSlug: string;
  onNavigate: (href: string) => void;
}) {
  const inputId = useId();
  const inNavigation = placement === "navigation";

  return (
    <div
      className={
        inNavigation
          ? "relative w-full lg:hidden"
          : "absolute left-1/2 top-1/2 z-50 hidden w-[min(36vw,28rem)] -translate-x-1/2 -translate-y-1/2 lg:block"
      }
    >
      <form
        role="search"
        onSubmit={(event) => event.preventDefault()}
      >
        <label htmlFor={inputId} className="sr-only">
          {t("docs.search.label")}
        </label>
        <div className="relative">
          <svg
            viewBox="0 0 24 24"
            className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-400"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            aria-hidden="true"
          >
            <circle cx="11" cy="11" r="6" />
            <path strokeLinecap="round" d="m16 16 4 4" />
          </svg>
          <input
            id={inputId}
            type="search"
            value={query}
            onChange={(event) => onQueryChange(event.target.value)}
            placeholder={t("docs.search.placeholder")}
            lang={lang}
            className="h-10 w-full rounded-md border border-slate-200 bg-slate-50 pl-9 pr-9 text-sm text-slate-900 outline-none transition placeholder:text-slate-400 focus:border-sky-500 focus:ring-2 focus:ring-sky-500/20 dark:border-slate-700 dark:bg-slate-900 dark:text-white"
          />
          {query && (
            <button
              type="button"
              onClick={() => onQueryChange("")}
              aria-label={t("docs.search.clear")}
              className="absolute right-2 top-1/2 inline-flex h-7 w-7 -translate-y-1/2 items-center justify-center rounded text-slate-400 hover:bg-slate-100 hover:text-slate-700 dark:hover:bg-slate-800 dark:hover:text-white"
            >
              <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
                <path strokeLinecap="round" d="M6 6l12 12M18 6 6 18" />
              </svg>
            </button>
          )}
        </div>
      </form>

      {query.trim() && (
        <div
          className={
            inNavigation
              ? "relative mt-2 max-h-[calc(100vh-14rem)] overflow-y-auto rounded-lg border border-slate-200 bg-white p-2 shadow-lg dark:border-slate-700 dark:bg-slate-900"
              : "absolute inset-x-0 top-12 max-h-[calc(100vh-6rem)] overflow-y-auto rounded-lg border border-slate-200 bg-white p-2 shadow-lg dark:border-slate-700 dark:bg-slate-900"
          }
        >
          {searching ? (
            <p role="status" className="px-2 py-2 text-sm text-slate-500 dark:text-slate-400">
              {t("docs.search.loading")}
            </p>
          ) : results.length === 0 ? (
            <p className="px-2 py-2 text-sm text-slate-500 dark:text-slate-400">
              {t("docs.search.empty")}
            </p>
          ) : (
            <ul className="space-y-0.5">
              {results.map((item) => (
                <li key={item.slug}>
                  <a
                    href={item.href}
                    onClick={(event) => handleDocLinkClick(event, onNavigate)}
                    aria-current={item.slug === activeSlug ? "page" : undefined}
                    className={
                      "block rounded-md px-3 py-2 text-sm transition " +
                      (item.slug === activeSlug
                        ? "bg-sky-50 font-medium text-sky-700 dark:bg-sky-950/40 dark:text-sky-300"
                        : "text-slate-700 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-200 dark:hover:bg-slate-800 dark:hover:text-white")
                    }
                  >
                    <span className="block">{item.title}</span>
                    {item.description && (
                      <span className="mt-0.5 block truncate text-xs text-slate-500 dark:text-slate-400">
                        {item.description}
                      </span>
                    )}
                  </a>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}

function DocNav({
  sections,
  activeSlug,
  onNavigate,
}: {
  sections: DocSection[];
  activeSlug: string;
  onNavigate: (href: string) => void;
}) {
  const sectionRefs = useRef<Record<string, HTMLDivElement | null>>({});
  const [highlightedKey, setHighlightedKey] = useState<string | null>(null);
  const activeSectionKey =
    sections.find((section) =>
      section.items.some((item) => item.slug === activeSlug),
    )?.key ?? null;

  useEffect(() => {
    if (!activeSectionKey) return;
    setHighlightedKey(activeSectionKey);
    const element = sectionRefs.current[activeSectionKey];
    if (typeof element?.scrollIntoView === "function") {
      element.scrollIntoView({ behavior: "smooth", block: "nearest" });
    }
    const timer = window.setTimeout(() => setHighlightedKey(null), 1400);
    return () => window.clearTimeout(timer);
  }, [activeSectionKey, activeSlug]);

  return (
    <nav aria-label={t("docs.nav.label")} className="space-y-6">
      {sections.map((section) => {
        const highlighted = highlightedKey === section.key;
        return (
          <div
            key={section.key}
            id={`docs-nav-section-${section.key}`}
            ref={(node) => {
              sectionRefs.current[section.key] = node;
            }}
            className={
              "rounded-md transition-all duration-500 " +
              (highlighted
                ? "bg-sky-50/70 ring-2 ring-sky-400/60 dark:bg-sky-950/30"
                : "")
            }
          >
            <p className="mb-2 px-2 text-xs font-semibold uppercase tracking-[0.14em] text-slate-500 dark:text-slate-400">
              {section.title}
            </p>
            <ul className="space-y-0.5">
              {section.items.map((item) => {
                const active = item.slug === activeSlug;
                return (
                  <li key={item.slug}>
                    <a
                      href={item.href}
                      onClick={(event) => handleDocLinkClick(event, onNavigate)}
                      aria-current={active ? "page" : undefined}
                      className={
                        "block rounded-md px-2 py-1.5 text-sm transition " +
                        (active
                          ? "bg-sky-50 font-medium text-sky-700 dark:bg-sky-950/40 dark:text-sky-300"
                          : "text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800/70 dark:hover:text-white")
                      }
                    >
                      {item.title}
                    </a>
                  </li>
                );
              })}
            </ul>
          </div>
        );
      })}
    </nav>
  );
}

function Toc({
  headings,
  activeId,
  onSelect,
}: {
  headings: DocHeading[];
  activeId: string;
  onSelect?: (id: string) => void;
}) {
  if (headings.length === 0) {
    return (
      <p className="text-sm text-slate-500 dark:text-slate-400">
        {t("docs.toc.empty")}
      </p>
    );
  }
  return (
    <nav aria-label={t("docs.toc.label")}>
      <p className="mb-3 text-xs font-semibold uppercase tracking-[0.14em] text-slate-500 dark:text-slate-400">
        {t("docs.on_this_page")}
      </p>
      <ul className="space-y-1 border-l border-slate-200 dark:border-slate-800">
        {headings.map((h) => {
          const active = h.id === activeId;
          return (
            <li key={h.id}>
              <a
                href={`#${h.id}`}
                onClick={() => onSelect?.(h.id)}
                className={
                  "block border-l-2 py-1 text-sm transition " +
                  (h.level === 3 ? "pl-5 " : "pl-3 ") +
                  (active
                    ? "-ml-px border-sky-500 font-medium text-sky-700 dark:text-sky-300"
                    : "-ml-px border-transparent text-slate-500 hover:border-slate-300 hover:text-slate-900 dark:text-slate-400 dark:hover:border-slate-600 dark:hover:text-white")
                }
              >
                {h.title}
              </a>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

function hashHeadingId(ids: string[]): string {
  if (typeof window === "undefined") return "";
  let hash = window.location.hash.replace(/^#/, "");
  try {
    hash = decodeURIComponent(hash);
  } catch {
    // abaikan hash yang rusak
  }
  return ids.includes(hash) ? hash : "";
}

export function useActiveHeading(headings: DocHeading[]): {
  activeId: string;
  activate: (id: string) => void;
} {
  const ids = useMemo(() => headings.map((h) => h.id), [headings]);
  const pinnedRef = useRef("");
  const [activeId, setActiveId] = useState<string>(
    () => hashHeadingId(ids) || ids[0] || "",
  );

  // Dipakai saat pengguna mengklik item TOC. Hash di URL bisa saja tidak
  // berubah (klik anchor yang sama), jadi kita pin langsung dari event klik.
  const activate = useCallback((id: string) => {
    if (!id) return;
    pinnedRef.current = id;
    setActiveId((prev) => (prev === id ? prev : id));
  }, []);

  useEffect(() => {
    if (ids.length === 0) {
      pinnedRef.current = "";
      setActiveId("");
      return;
    }

    // Heading dari hash (landing/klik TOC/back-forward) dipin agar tetap
    // aktif walau halaman terlalu pendek untuk menggulirnya sampai offset.
    pinnedRef.current = hashHeadingId(ids);

    const pickFromScroll = () => {
      const offset = 128;
      let current = ids[0] ?? "";
      for (const id of ids) {
        const el = document.getElementById(id);
        if (!el) continue;
        if (el.getBoundingClientRect().top <= offset) {
          current = id;
        }
      }

      // Saat berada di paling bawah halaman, aktifkan heading terakhir.
      const scrolledToBottom =
        window.innerHeight + window.scrollY >=
        document.documentElement.scrollHeight - 40;
      if (scrolledToBottom) {
        current = ids[ids.length - 1] ?? current;
      }
      return current;
    };

    const sync = () => {
      const pinned = pinnedRef.current;
      if (pinned) {
        if (document.getElementById(pinned)) {
          setActiveId((prev) => (prev === pinned ? prev : pinned));
          return;
        }
        pinnedRef.current = "";
      }
      const current = pickFromScroll();
      setActiveId((prev) => (prev === current ? prev : current));
    };

    // Lepas pin hanya saat pengguna benar-benar menggulir sendiri, supaya
    // smooth-scroll menuju anchor tidak langsung menimpa heading target.
    const releasePin = () => {
      if (!pinnedRef.current) return;
      pinnedRef.current = "";
      sync();
    };

    const onKeyDown = (event: KeyboardEvent) => {
      if (
        [
          "ArrowUp",
          "ArrowDown",
          "PageUp",
          "PageDown",
          "Home",
          "End",
          " ",
        ].includes(event.key)
      ) {
        releasePin();
      }
    };

    let ticking = false;
    const onScroll = () => {
      if (ticking) return;
      ticking = true;
      window.requestAnimationFrame(() => {
        sync();
        ticking = false;
      });
    };

    const onHashChange = () => {
      pinnedRef.current = hashHeadingId(ids);
      sync();
    };

    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll);
    window.addEventListener("hashchange", onHashChange);
    window.addEventListener("wheel", releasePin, { passive: true });
    window.addEventListener("touchmove", releasePin, { passive: true });
    window.addEventListener("keydown", onKeyDown);

    // Inisialisasi: hormati hash jika ada, lalu sinkronkan dengan posisi scroll.
    sync();

    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
      window.removeEventListener("hashchange", onHashChange);
      window.removeEventListener("wheel", releasePin);
      window.removeEventListener("touchmove", releasePin);
      window.removeEventListener("keydown", onKeyDown);
    };
  }, [ids]);

  return { activeId, activate };
}

export function DocsPage({ lang, sections, page }: Props) {
  const brand = readBrand();
  const [navOpen, setNavOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState(() =>
    typeof window === "undefined"
      ? ""
      : new URLSearchParams(window.location.search).get("q") ?? "",
  );
  const [searchResults, setSearchResults] = useState<DocSearchResult[]>([]);
  const [searching, setSearching] = useState(false);
  const [currentPage, setCurrentPage] = useState(page);
  const [isNavigating, setIsNavigating] = useState(false);
  const [navigationError, setNavigationError] = useState(false);
  const [showBackToTop, setShowBackToTop] = useState(false);
  const currentPageRef = useRef(currentPage);
  currentPageRef.current = currentPage;
  const navigationRef = useRef<AbortController | null>(null);
  const { activeId, activate } = useActiveHeading(currentPage.headings);
  const articleRef = useRef<HTMLElement | null>(null);
  const activeSlug = currentPage.slug;

  useEffect(() => {
    const onScroll = () => {
      setShowBackToTop(window.scrollY > 320);
    };
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  const updateSearchQuery = useCallback((query: string) => {
    setSearchQuery(query);
    const url = new URL(window.location.href);
    if (query.trim()) {
      url.searchParams.set("q", query);
    } else {
      url.searchParams.delete("q");
    }
    window.history.replaceState(null, "", `${url.pathname}${url.search}${url.hash}`);
  }, []);

  useEffect(() => {
    const query = searchQuery.trim();
    if (!query) {
      setSearchResults([]);
      setSearching(false);
      return;
    }

    const controller = new AbortController();
    const timeout = window.setTimeout(() => {
      setSearching(true);
      void fetch(
        `/api/docs/${lang}/search?q=${encodeURIComponent(query)}`,
        { credentials: "include", signal: controller.signal },
      )
        .then(async (response) => {
          if (!response.ok) {
            throw new Error(`Docs search failed with status ${response.status}`);
          }
          const result = (await response.json()) as { results?: DocSearchResult[] };
          if (!Array.isArray(result.results)) {
            throw new Error("Docs search response is missing results");
          }
          setSearchResults(result.results);
        })
        .catch((error: unknown) => {
          if (controller.signal.aborted) return;
          console.error("Failed to search documentation.", error);
          setSearchResults([]);
        })
        .finally(() => {
          if (!controller.signal.aborted) setSearching(false);
        });
    }, 180);

    return () => {
      window.clearTimeout(timeout);
      controller.abort();
    };
  }, [lang, searchQuery]);

  const navigateTo = useCallback(async (href: string, pushHistory = true) => {
    const target = new URL(href, window.location.href);
    const match = target.pathname.match(/^\/docs\/(id|en)\/([^/]+)$/);
    if (target.origin !== window.location.origin || !match) return;

    setNavOpen(false);
    if (match[1] !== lang) {
      window.location.assign(target.href);
      return;
    }
    if (target.pathname === `/docs/${lang}/${currentPageRef.current.slug}`) return;

    navigationRef.current?.abort();
    const controller = new AbortController();
    navigationRef.current = controller;
    setIsNavigating(true);
    setNavigationError(false);

    try {
      const response = await fetch(`/api/docs/${match[1]}/${match[2]}`, {
        credentials: "include",
        signal: controller.signal,
      });
      if (!response.ok) {
        throw new Error(`Docs request failed with status ${response.status}`);
      }

      const result = (await response.json()) as { current?: DocPage };
      if (!result.current?.slug || !Array.isArray(result.current.headings)) {
        throw new Error("Docs response is missing page data");
      }

      setCurrentPage(result.current);
      if (pushHistory) {
        const search = target.search || (
          searchQuery.trim()
            ? `?q=${encodeURIComponent(searchQuery)}`
            : ""
        );
        window.history.pushState(
          null,
          "",
          `${target.pathname}${search}${target.hash}`,
        );
      }
      document.title = `${result.current.title} — ${t("docs.brand")}`;
      document
        .querySelector<HTMLMetaElement>('meta[name="description"]')
        ?.setAttribute("content", result.current.description);
      document
        .querySelector<HTMLLinkElement>('link[rel="canonical"]')
        ?.setAttribute("href", `/docs/${lang}/${result.current.slug}`);
      for (const language of ["id", "en"] as const) {
        document
          .querySelector<HTMLLinkElement>(
            `link[rel="alternate"][hreflang="${language}"]`,
          )
          ?.setAttribute(
            "href",
            `/docs/${language}/${result.current.slug}`,
          );
      }
      document
        .querySelector<HTMLLinkElement>(
          'link[rel="alternate"][hreflang="x-default"]',
        )
        ?.setAttribute("href", `/docs/id/${result.current.slug}`);
      window.scrollTo(0, 0);
    } catch (error: unknown) {
      if (controller.signal.aborted) return;
      console.error("Failed to navigate to documentation page.", error);
      setNavigationError(true);
      if (!pushHistory) {
        window.history.replaceState(
          null,
          "",
          `/docs/${lang}/${currentPageRef.current.slug}`,
        );
      }
    } finally {
      if (navigationRef.current === controller) {
        navigationRef.current = null;
        setIsNavigating(false);
      }
    }
  }, [lang, searchQuery]);

  useEffect(() => {
    const onPopState = () => {
      void navigateTo(window.location.href, false);
    };
    window.addEventListener("popstate", onPopState);
    return () => {
      window.removeEventListener("popstate", onPopState);
      navigationRef.current?.abort();
    };
  }, [navigateTo]);

  useLayoutEffect(() => {
    const article = articleRef.current;
    if (!article) return;

    const diagrams: {
      element: HTMLDivElement;
      id: string;
      source: string;
    }[] = [];
    for (const [index, code] of Array.from(
      article.querySelectorAll("pre > code.language-mermaid"),
    ).entries()) {
      const pre = code.parentElement;
      if (!pre) continue;

      const source = code.textContent ?? "";
      const nodeCount = source.match(/\b[\w-]+(?=\s*\[)/g)?.length ?? 0;
      const labelBreaks = source.match(/<br\s*\/?>/gi)?.length ?? 0;
      const element = document.createElement("div");
      element.className = "mermaid is-loading";
      // Reserve space before async rendering so the article doesn't jump.
      element.style.minHeight = `${Math.max(224, nodeCount * 36 + labelBreaks * 16 + 24)}px`;
      element.setAttribute("aria-busy", "true");

      const loader = document.createElement("span");
      loader.className = "mermaid-loader";
      loader.setAttribute("role", "status");
      loader.textContent = t("docs.mermaid.loading");
      element.append(loader);
      pre.replaceWith(element);
      diagrams.push({
        element,
        id: `gatra-docs-${currentPage.slug}-${index}`,
        source,
      });
    }

    if (diagrams.length === 0) return;

    let disposed = false;
    let renderVersion = 0;
    let onThemeChange: (() => void) | undefined;

    const showRenderError = (element: HTMLDivElement) => {
      element.classList.remove("is-loading");
      element.setAttribute("aria-busy", "false");
      const error = document.createElement("span");
      error.className = "mermaid-error";
      error.setAttribute("role", "alert");
      error.textContent = t("docs.mermaid.error");
      element.replaceChildren(error);
    };

    void import("mermaid")
      .then(({ default: mermaid }) => {
        if (disposed) return;

        const renderForCurrentTheme = () => {
          const currentRender = ++renderVersion;
          const theme = document.documentElement.classList.contains("dark")
            ? "dark"
            : "neutral";
          // Samakan tipografi diagram dengan teks prosa di halaman ini.
          const proseStyle = window.getComputedStyle(document.body);

          mermaid.initialize({
            startOnLoad: false,
            securityLevel: "strict",
            theme,
            themeVariables: {
              fontFamily: proseStyle.fontFamily,
              fontSize: proseStyle.fontSize,
            },
            flowchart: {
              nodeSpacing: 26,
              rankSpacing: 32,
              curve: "linear",
            },
          });

          void Promise.all(
            diagrams.map(async ({ element, id, source }) => {
              try {
                const { svg, bindFunctions } = await mermaid.render(id, source);
                if (disposed || currentRender !== renderVersion) return;
                element.innerHTML = svg;
                bindFunctions?.(element);
                element.classList.remove("is-loading");
                element.setAttribute("aria-busy", "false");
              } catch (error: unknown) {
                if (disposed || currentRender !== renderVersion) return;
                console.error(`Failed to render Mermaid diagram "${id}".`, error);
                showRenderError(element);
              }
            }),
          );
        };

        onThemeChange = renderForCurrentTheme;
        window.addEventListener(THEME_EVENT, renderForCurrentTheme);
        renderForCurrentTheme();
      })
      .catch((error: unknown) => {
        if (disposed) return;
        console.error("Failed to load Mermaid renderer in docs.", error);
        diagrams.forEach(({ element }) => showRenderError(element));
      });

    return () => {
      disposed = true;
      renderVersion++;
      if (onThemeChange) {
        window.removeEventListener(THEME_EVENT, onThemeChange);
      }
    };
  }, [currentPage.html, currentPage.slug]);

  return (
    <div className="min-h-screen bg-slate-50 text-slate-900 dark:bg-slate-950 dark:text-slate-100">
      <header className="sticky top-0 z-40 flex h-16 shrink-0 items-center justify-between border-b border-slate-200/70 bg-white/90 px-4 backdrop-blur-md sm:px-6 dark:border-slate-800/70 dark:bg-slate-950/90">
        <div className="flex min-w-0 items-center gap-3">
          <button
            type="button"
            className="inline-flex h-9 w-9 items-center justify-center rounded-md border border-slate-200 text-slate-600 hover:bg-slate-100 lg:hidden dark:border-slate-700 dark:text-slate-300 dark:hover:bg-slate-800"
            aria-label={navOpen ? t("docs.close_nav") : t("docs.open_nav")}
            aria-expanded={navOpen}
            aria-controls="docs-sidebar"
            onClick={() => setNavOpen((v) => !v)}
          >
            <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
              {navOpen ? (
                <path strokeLinecap="round" d="M6 6l12 12M18 6 6 18" />
              ) : (
                <path strokeLinecap="round" d="M4 7h16M4 12h16M4 17h16" />
              )}
            </svg>
          </button>
          <a href="/" aria-label={brand?.name || "Gatra Framework"} className="flex items-center gap-2">
            {brand?.icon ? (
              <BrandIcon src={brand.icon} className="h-6 w-6 shrink-0" />
            ) : (
              <LogoIcon className="h-6 w-6 shrink-0" />
            )}
          </a>
          <a
            href="/docs"
            className="hidden text-sm font-medium text-slate-600 hover:text-slate-900 sm:inline dark:text-slate-300 dark:hover:text-white"
          >
            {t("app.menu.docs")}
          </a>
        </div>
        <DocsSearch
          placement="header"
          lang={lang}
          query={searchQuery}
          onQueryChange={updateSearchQuery}
          results={searchResults}
          searching={searching}
          activeSlug={activeSlug}
          onNavigate={(href) => void navigateTo(href)}
        />
        <div className="flex items-center gap-2">
          <a
            href="/app"
            className="hidden rounded-md px-3 py-1.5 text-sm font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900 sm:inline-flex dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white"
          >
            {t("landing.cta.primary")}
          </a>
          <ThemeSwitch />
          <LangSwitch
            onSelect={(nextLanguage) => {
              if (nextLanguage !== lang) {
                const search = searchQuery.trim()
                  ? `?q=${encodeURIComponent(searchQuery)}`
                  : "";
                const translatedPath =
                  `/docs/${nextLanguage}/${currentPageRef.current.slug}${search}`;
                window.location.assign(translatedPath);
              }
            }}
          />
        </div>
      </header>

      {sections.length > 0 && (
        <nav
          aria-label={t("docs.nav.label")}
          className="hidden border-b border-slate-200/70 bg-white/90 backdrop-blur-md lg:block dark:border-slate-800/70 dark:bg-slate-950/90"
        >
          <div className="mx-auto w-full max-w-[1440px] px-4 sm:px-6">
            <div
              role="tablist"
              aria-label={t("docs.nav.label")}
              className="flex gap-1 overflow-x-auto py-2"
              onKeyDown={(event) => {
                const tabs = sections;
                const currentIndex = tabs.findIndex(
                  (section) => section.title === currentPage.section,
                );
                let nextIndex: number | undefined;
                if (event.key === "ArrowRight") {
                  nextIndex =
                    currentIndex < 0
                      ? 0
                      : (currentIndex + 1) % tabs.length;
                } else if (event.key === "ArrowLeft") {
                  nextIndex =
                    currentIndex < 0
                      ? tabs.length - 1
                      : (currentIndex - 1 + tabs.length) % tabs.length;
                } else if (event.key === "Home") {
                  nextIndex = 0;
                } else if (event.key === "End") {
                  nextIndex = tabs.length - 1;
                }
                if (nextIndex === undefined) return;
                event.preventDefault();
                const next = tabs[nextIndex];
                const first = next?.items[0];
                if (first) void navigateTo(first.href);
                const button = document.getElementById(
                  `docs-section-tab-${next?.key}`,
                );
                button?.focus();
              }}
            >
              {sections.map((section) => {
                const active = section.title === currentPage.section;
                return (
                  <button
                    key={section.key}
                    id={`docs-section-tab-${section.key}`}
                    type="button"
                    role="tab"
                    aria-selected={active}
                    tabIndex={active ? 0 : -1}
                    onClick={(event) => {
                      event.currentTarget.focus();
                      const first = section.items[0];
                      if (first) void navigateTo(first.href);
                    }}
                    className={
                      "shrink-0 rounded-md border border-slate-200 px-3 py-1.5 text-sm font-medium transition focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-sky-500/40 dark:border-slate-700 " +
                      (active
                        ? "bg-sky-50 text-sky-700 dark:bg-sky-950/40 dark:text-sky-300"
                        : "text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white")
                    }
                  >
                    {section.title}
                  </button>
                );
              })}
            </div>
          </div>
        </nav>
      )}

      <div className="mx-auto flex w-full max-w-[1440px]">
        {/* Left sidebar */}
        <aside
          id="docs-sidebar"
          className={
            "fixed inset-y-0 left-0 top-16 z-30 w-72 shrink-0 overflow-y-auto border-r border-slate-200/70 bg-slate-50 px-5 py-8 transition-transform lg:sticky lg:inset-y-auto lg:top-16 lg:h-[calc(100vh-4rem)] lg:translate-x-0 dark:border-slate-800/70 dark:bg-slate-950 " +
            (navOpen ? "translate-x-0" : "-translate-x-full")
          }
        >
          <div className="mb-6 lg:hidden">
            <DocsSearch
              placement="navigation"
              lang={lang}
              query={searchQuery}
              onQueryChange={updateSearchQuery}
              results={searchResults}
              searching={searching}
              activeSlug={activeSlug}
              onNavigate={(href) => void navigateTo(href)}
            />
          </div>
          <DocNav
            sections={sections}
            activeSlug={activeSlug}
            onNavigate={(href) => void navigateTo(href)}
          />
        </aside>
        {navOpen && (
          <button
            type="button"
            aria-label={t("docs.close_nav")}
            className="fixed inset-0 top-16 z-20 bg-slate-900/20 lg:hidden"
            onClick={() => setNavOpen(false)}
          />
        )}

        {/* Main content */}
        <main
          aria-busy={isNavigating}
          className="min-w-0 flex-1 px-6 py-10 lg:px-10 xl:px-14"
        >
          {navigationError && (
            <p role="alert" className="mx-auto mb-6 max-w-3xl text-sm text-red-600 dark:text-red-400">
              {t("docs.navigation_error")}
            </p>
          )}
          <div className="mx-auto max-w-3xl">
            <p className="mb-3 text-sm font-medium text-sky-600 dark:text-sky-400">
              {currentPage.section}
            </p>
            <h1 className="text-3xl font-bold tracking-tight text-slate-900 sm:text-4xl dark:text-white">
              {currentPage.title}
            </h1>
            {currentPage.description && (
              <p className="mt-4 text-lg leading-7 text-slate-600 dark:text-slate-300">
                {currentPage.description}
              </p>
            )}

            <article
              ref={articleRef}
              className="docs-prose mt-10"
              dangerouslySetInnerHTML={{ __html: currentPage.html }}
            />

            <hr className="mt-12 border-slate-200 dark:border-slate-800" />
            <div className="mt-6 grid gap-4 sm:grid-cols-2">
              {currentPage.prev ? (
                <a
                  href={currentPage.prev.href}
                  onClick={(event) => handleDocLinkClick(event, (href) => void navigateTo(href))}
                  className="group rounded-lg border border-slate-200 p-4 transition hover:border-sky-300 hover:bg-sky-50/50 dark:border-slate-800 dark:hover:border-sky-800 dark:hover:bg-sky-950/20"
                >
                  <div className="text-xs font-medium uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    {t("docs.prev")}
                  </div>
                  <div className="mt-1 text-sm font-semibold text-slate-900 group-hover:text-sky-700 dark:text-white dark:group-hover:text-sky-300">
                    ← {currentPage.prev.title}
                  </div>
                </a>
              ) : (
                <div />
              )}
              {currentPage.next ? (
                <a
                  href={currentPage.next.href}
                  onClick={(event) => handleDocLinkClick(event, (href) => void navigateTo(href))}
                  className="group rounded-lg border border-slate-200 p-4 text-right transition hover:border-sky-300 hover:bg-sky-50/50 dark:border-slate-800 dark:hover:border-sky-800 dark:hover:bg-sky-950/20"
                >
                  <div className="text-xs font-medium uppercase tracking-wide text-slate-500 dark:text-slate-400">
                    {t("docs.next")}
                  </div>
                  <div className="mt-1 text-sm font-semibold text-slate-900 group-hover:text-sky-700 dark:text-white dark:group-hover:text-sky-300">
                    {currentPage.next.title} →
                  </div>
                </a>
              ) : (
                <div />
              )}
            </div>
          </div>
        </main>

        {/* Right TOC */}
        <aside className="hidden w-64 shrink-0 xl:block">
          <div className="sticky top-24 max-h-[calc(100vh-7rem)] overflow-y-auto px-5 py-8">
            <Toc
              headings={currentPage.headings}
              activeId={activeId}
              onSelect={activate}
            />
          </div>
        </aside>
      </div>

      {showBackToTop && (
        <button
          type="button"
          aria-label={t("docs.back_to_top")}
          onClick={() => window.scrollTo({ top: 0, behavior: "smooth" })}
          className="fixed bottom-6 right-6 z-50 inline-flex h-10 w-10 items-center justify-center rounded-full border border-slate-200 bg-white text-slate-600 shadow-lg transition hover:bg-slate-100 hover:text-slate-900 dark:border-slate-700 dark:bg-slate-900 dark:text-slate-300 dark:hover:bg-slate-800 dark:hover:text-white"
        >
          <svg viewBox="0 0 24 24" className="h-5 w-5" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
            <path strokeLinecap="round" d="M12 19V5M5 12l7-7 7 7" />
          </svg>
        </button>
      )}
    </div>
  );
}
