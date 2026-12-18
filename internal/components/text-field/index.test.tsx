import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { TextField } from "./index";

describe("TextField", () => {
  it("renders a labeled single-line field and forwards changes", () => {
    const onChange = vi.fn();
    render(
      <TextField
        id="task-title"
        label="Task title"
        hideLabel
        value=""
        onChange={onChange}
        placeholder="Add a task"
      />,
    );

    const field = screen.getByRole("textbox", { name: "Task title" });
    expect(field.getAttribute("placeholder")).toBe("Add a task");
    expect(field.className).toContain("rounded");
    expect(field.className).toContain("focus-visible:ring-2");
    fireEvent.change(field, { target: { value: "Prepare release" } });
    expect(onChange).toHaveBeenCalledOnce();
  });

  it("renders a labeled textarea with its native attributes", () => {
    render(
      <TextField
        as="textarea"
        id="task-details"
        label="Task details"
        rows={3}
        value="Notes"
        onChange={vi.fn()}
      />,
    );

    const field = screen.getByRole("textbox", { name: "Task details" });
    expect(field.tagName).toBe("TEXTAREA");
    expect(field.className).toContain("rounded");
    expect(field.getAttribute("rows")).toBe("3");
  });
});
