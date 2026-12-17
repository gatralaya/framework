import { act, cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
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
      document.querySelector('[data-task-transition-skeleton="true"]'),
    ).not.toBeNull();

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

  it("shows the target skeleton before displaying a changed view", async () => {
    vi.useFakeTimers();
    const { rerender } = render(
      <TaskLoadingTransition loading={false} view="board">
        <p>Loaded board</p>
      </TaskLoadingTransition>,
    );

    expect(screen.getByText("Loaded board")).toBeTruthy();
    rerender(
      <TaskLoadingTransition loading={false} view="list">
        <p>Loaded list</p>
      </TaskLoadingTransition>,
    );

    expect(
      document.querySelector('[data-task-transition-skeleton="true"]'),
    ).not.toBeNull();
    expect(screen.getByText("Loaded list").parentElement?.className).toContain(
      "opacity-0",
    );

    await act(async () => {
      await vi.advanceTimersByTimeAsync(16);
    });
    expect(screen.getByText("Loaded list").parentElement?.className).toContain(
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
  });
});
