import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Checkbox } from "./index";

describe("Checkbox", () => {
  it("renders an accessible native checkbox and forwards changes", () => {
    const onChange = vi.fn();
    render(
      <Checkbox
        aria-label="Mark task complete"
        checked={false}
        onChange={onChange}
      />,
    );

    const checkbox = screen.getByRole("checkbox", { name: "Mark task complete" });
    expect(checkbox.className).toContain("focus-visible:ring-2");
    fireEvent.click(checkbox);
    expect(onChange).toHaveBeenCalledOnce();
  });
});
