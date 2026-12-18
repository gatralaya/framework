import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { CloseButton } from "./index";

describe("CloseButton", () => {
  it("renders a labeled button with a close icon and invokes its action", () => {
    const onClick = vi.fn();
    render(<CloseButton aria-label="Remove task" onClick={onClick} />);

    const button = screen.getByRole("button", { name: "Remove task" });
    expect(button.getAttribute("type")).toBe("button");
    expect(button.className).toContain("rounded");
    expect(button.querySelector("svg")?.getAttribute("aria-hidden")).toBe("true");
    fireEvent.click(button);
    expect(onClick).toHaveBeenCalledOnce();
  });
});
