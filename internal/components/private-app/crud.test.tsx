import { fireEvent, render, screen } from "@testing-library/react";
import type { FormEvent } from "react";
import { describe, expect, it, vi } from "vitest";
import { CrudCollectionState, CrudForm } from "./crud";

describe("shared private-app CRUD patterns", () => {
  it("uses a keyboard-submittable form with focusable busy-safe actions and an announced error", () => {
    const onSubmit = vi.fn((event: FormEvent<HTMLFormElement>) =>
      event.preventDefault(),
    );
    const onCancel = vi.fn();
    const { rerender } = render(
      <CrudForm
        ariaLabel="Rename item"
        onSubmit={onSubmit}
        error="Could not save"
        submitLabel="Save"
        cancelLabel="Cancel"
        onCancel={onCancel}
      >
        <label>
          Name
          <input aria-label="Name" defaultValue="Current" />
        </label>
      </CrudForm>,
    );

    const form = screen.getByRole("form", { name: "Rename item" });
    const submit = screen.getByRole("button", { name: "Save" });
    expect(screen.getByRole("alert").textContent).toBe("Could not save");
    expect(submit.getAttribute("type")).toBe("submit");
    expect(screen.getByRole("button", { name: "Cancel" }).getAttribute("type")).toBe("button");
    submit.focus();
    expect(document.activeElement).toBe(submit);
    fireEvent.submit(form);
    expect(onSubmit).toHaveBeenCalledOnce();

    rerender(
      <CrudForm
        ariaLabel="Rename item"
        onSubmit={onSubmit}
        busy
        submitLabel="Save"
        cancelLabel="Cancel"
        onCancel={onCancel}
      >
        <input aria-label="Name" defaultValue="Current" />
      </CrudForm>,
    );
    expect(screen.getByRole("form", { name: "Rename item" }).getAttribute("aria-busy")).toBe("true");
    expect(screen.getByRole("button", { name: "Save" }).hasAttribute("disabled")).toBe(true);
    expect(screen.getByRole("button", { name: "Cancel" }).hasAttribute("disabled")).toBe(true);
  });

  it("shares accessible loading and empty collection states without replacing module content", () => {
    const { rerender } = render(
      <CrudCollectionState
        loading
        loadingContent={<span>Loading projects</span>}
        empty={false}
        emptyContent={<span>No projects</span>}
      >
        <span>Project rows</span>
      </CrudCollectionState>,
    );
    expect(screen.getByRole("status").getAttribute("aria-busy")).toBe("true");
    expect(screen.getByText("Loading projects")).toBeTruthy();

    rerender(
      <CrudCollectionState
        loading={false}
        loadingContent={<span>Loading projects</span>}
        error="Could not load projects"
        empty={false}
        emptyContent={<span>No projects</span>}
      >
        <span>Project rows</span>
      </CrudCollectionState>,
    );
    expect(screen.getByRole("alert").textContent).toBe("Could not load projects");

    rerender(
      <CrudCollectionState
        loading={false}
        loadingContent={<span>Loading projects</span>}
        empty
        emptyContent={<span>No projects</span>}
      >
        <span>Project rows</span>
      </CrudCollectionState>,
    );
    expect(screen.getByRole("status").textContent).toBe("No projects");

    rerender(
      <CrudCollectionState
        loading={false}
        loadingContent={<span>Loading projects</span>}
        empty={false}
        emptyContent={<span>No projects</span>}
      >
        <span>Project rows</span>
      </CrudCollectionState>,
    );
    expect(screen.getByText("Project rows")).toBeTruthy();
  });
});
