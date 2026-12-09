import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { MarkdownPreview } from "./MarkdownPreview";

describe("MarkdownPreview", () => {
  it("renders Markdown and GitHub Flavored Markdown", () => {
    render(
      <MarkdownPreview
        content={
          "## Notes\n\n**Important**\n\n- First item\n\n| Field |\n| --- |\n| Value |\n\n~~old~~"
        }
        emptyLabel="Nothing to preview"
      />,
    );

    expect(screen.getByRole("heading", { name: "Notes" })).toBeTruthy();
    expect(screen.getByText("Important").tagName).toBe("STRONG");
    expect(screen.getByRole("listitem").textContent).toBe("First item");
    expect(screen.getByRole("table")).toBeTruthy();
    expect(screen.getByText("old").tagName).toBe("DEL");
  });

  it("uses compact typography for the full Markdown preview", () => {
    const { container } = render(
      <MarkdownPreview
        compact
        content={
          "# Title\n\n## Section\n\n### Subsection\n\nBody text\n\n```txt\ncode\n```\n\n| Field |\n| --- |\n| Value |"
        }
        emptyLabel="Nothing to preview"
      />,
    );

    expect(container.querySelector(".break-words")?.className).toContain(
      "text-xs",
    );
    expect(screen.getByRole("heading", { level: 1 }).className).toContain(
      "text-sm",
    );
    expect(screen.getByRole("heading", { level: 2 }).className).toContain(
      "text-xs",
    );
    expect(screen.getByRole("heading", { level: 3 }).className).toContain(
      "text-xs",
    );
    expect(container.querySelector("pre")?.className).toContain("text-[11px]");
    expect(screen.getByRole("table").className).toContain("text-[11px]");
  });

  it("does not render raw HTML from Markdown content", () => {
    const { container } = render(
      <MarkdownPreview
        content={'<img src=x onerror="alert(1)">'}
        emptyLabel="Nothing to preview"
      />,
    );

    expect(container.querySelector("img")).toBeNull();
  });

  it("shows a placeholder for an empty preview", () => {
    render(<MarkdownPreview content=" " emptyLabel="Nothing to preview" />);
    expect(screen.getByText("Nothing to preview")).toBeTruthy();
  });
});
