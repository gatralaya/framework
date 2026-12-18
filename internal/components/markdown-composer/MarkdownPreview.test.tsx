import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { MarkdownPreview } from "./MarkdownPreview";

const showModalDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "showModal",
);
const closeDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "close",
);
const createObjectURLDescriptor = Object.getOwnPropertyDescriptor(
  URL,
  "createObjectURL",
);
const revokeObjectURLDescriptor = Object.getOwnPropertyDescriptor(
  URL,
  "revokeObjectURL",
);

beforeEach(() => {
  Object.defineProperty(HTMLDialogElement.prototype, "showModal", {
    configurable: true,
    value(this: HTMLDialogElement) {
      this.setAttribute("open", "");
    },
  });
  Object.defineProperty(HTMLDialogElement.prototype, "close", {
    configurable: true,
    value(this: HTMLDialogElement) {
      this.removeAttribute("open");
      this.dispatchEvent(new Event("close"));
    },
  });
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  if (showModalDescriptor) {
    Object.defineProperty(HTMLDialogElement.prototype, "showModal", showModalDescriptor);
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  }
  if (closeDescriptor) {
    Object.defineProperty(HTMLDialogElement.prototype, "close", closeDescriptor);
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
  if (createObjectURLDescriptor) {
    Object.defineProperty(URL, "createObjectURL", createObjectURLDescriptor);
  } else {
    Reflect.deleteProperty(URL, "createObjectURL");
  }
  if (revokeObjectURLDescriptor) {
    Object.defineProperty(URL, "revokeObjectURL", revokeObjectURLDescriptor);
  } else {
    Reflect.deleteProperty(URL, "revokeObjectURL");
  }
});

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
    const table = screen.getByRole("table");
    expect(table).toBeTruthy();
    expect(table.parentElement?.className).toContain("rounded");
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

  it("opens task attachment images in a viewer modal", async () => {
    const createObjectURL = vi.fn(() => "blob:attachment-image");
    const revokeObjectURL = vi.fn();
    Object.defineProperty(URL, "createObjectURL", {
      configurable: true,
      value: createObjectURL,
    });
    Object.defineProperty(URL, "revokeObjectURL", {
      configurable: true,
      value: revokeObjectURL,
    });
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      headers: { get: () => "image/png" },
      blob: () => Promise.resolve(new Blob(["image"], { type: "image/png" })),
    });
    vi.stubGlobal("fetch", fetchMock);

    render(
      <MarkdownPreview
        content="![diagram](/owner/api/tasks/attachments/workspace-1/attachment-1/diagram.png)"
        emptyLabel="Nothing to preview"
        attachmentViewer={{
          openLabel: "Open {name} in viewer",
          title: "Image preview",
          closeLabel: "Close image preview",
          errorLabel: "The image could not be opened.",
        }}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", { name: "Open diagram in viewer" }),
    );

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner/api/tasks/attachments/workspace-1/attachment-1/diagram.png",
        { credentials: "include" },
      ),
    );
    const dialog = await screen.findByRole("dialog");
    expect(dialog.querySelector("img")?.getAttribute("src")).toBe(
      "blob:attachment-image",
    );
    expect(createObjectURL).toHaveBeenCalledOnce();

    fireEvent.click(screen.getByRole("button", { name: "Close image preview" }));
    await waitFor(() => expect(revokeObjectURL).toHaveBeenCalledWith(
      "blob:attachment-image",
    ));
  });

  it("opens image attachment links in the viewer instead of downloading", async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      headers: { get: () => "image/jpeg" },
      blob: () => Promise.resolve(new Blob(["image"], { type: "image/jpeg" })),
    });
    vi.stubGlobal("fetch", fetchMock);
    Object.defineProperty(URL, "createObjectURL", {
      configurable: true,
      value: vi.fn(() => "blob:image-link"),
    });

    render(
      <MarkdownPreview
        content="[photo.jpg](/owner/api/tasks/attachments/workspace-1/attachment-1/photo.jpg)"
        emptyLabel="Nothing to preview"
        attachmentViewer={{
          openLabel: "Open {name} in viewer",
          title: "Image preview",
          closeLabel: "Close image preview",
          errorLabel: "The image could not be opened.",
        }}
      />,
    );

    fireEvent.click(screen.getByRole("link", { name: "photo.jpg" }));

    await waitFor(() =>
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner/api/tasks/attachments/workspace-1/attachment-1/photo.jpg",
        { credentials: "include" },
      ),
    );
    expect(await screen.findByRole("dialog")).toBeTruthy();
  });

  it("keeps external images on the normal Markdown image path", () => {
    render(
      <MarkdownPreview
        content="![external](https://example.test/image.png)"
        emptyLabel="Nothing to preview"
        attachmentViewer={{
          openLabel: "Open {name} in viewer",
          title: "Image preview",
          closeLabel: "Close image preview",
          errorLabel: "The image could not be opened.",
        }}
      />,
    );

    expect(screen.getByRole("img", { name: "external" })).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Open external in viewer" }),
    ).toBeNull();
  });

  it("does not treat a cross-origin attachment-shaped URL as a viewer target", () => {
    render(
      <MarkdownPreview
        content="![external](https://example.test/owner/api/tasks/attachments/workspace-1/attachment-1/image.png)"
        emptyLabel="Nothing to preview"
        attachmentViewer={{
          openLabel: "Open {name} in viewer",
          title: "Image preview",
          closeLabel: "Close image preview",
          errorLabel: "The image could not be opened.",
        }}
      />,
    );

    expect(screen.getByRole("img", { name: "external" })).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Open external in viewer" }),
    ).toBeNull();
  });
});
