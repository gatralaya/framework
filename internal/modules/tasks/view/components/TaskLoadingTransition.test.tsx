import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/app/view/i18n";
import { TaskLoadingTransition } from "./TaskLoadingTransition";

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("TaskLoadingTransition", () => {
  it("cross-fades the loaded view over the skeleton, then removes the skeleton", async () => {
    vi.useFakeTimers();
    const { rerender } = render(
      <TaskLoadingTransition loading view="list">
        <p>Loaded tasks</p>
      </TaskLoadingTransition>,
    );

    expect(
      screen.getByRole("status", { name: t("auth.form.loading") }),
    ).toBeTruthy();

    rerender(
      <TaskLoadingTransition loading={false} view="list">
        <p>Loaded tasks</p>
      </TaskLoadingTransition>,
    );
    expect(screen.getByText("Loaded tasks").parentElement?.className).toContain(
      "opacity-0",
    );
    expect(
      document.querySelector('[data-task-transition-skeleton="true"]'),
    ).not.toBeNull();

    await act(async () => {
      await vi.advanceTimersByTimeAsync(16);
    });
    expect(screen.getByText("Loaded tasks").parentElement?.className).toContain(
      "opacity-100",
    );
    expect(
      document
        .querySelector('[data-task-transition-skeleton="true"]')
        ?.className,
    ).toContain("opacity-0");

    await act(async () => {
      await vi.advanceTimersByTimeAsync(200);
    });
    expect(
      document.querySelector('[data-task-transition-skeleton="true"]'),
    ).toBeNull();
    expect(screen.getByText("Loaded tasks")).toBeTruthy();
  });
});
