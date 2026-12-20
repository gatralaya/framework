import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { t } from "../../../app/view/i18n";
import type { Sprint, SprintTask } from "../plan_types";
import { GanttChart } from "./plan_GanttChart";

const sprint: Sprint = {
  id: "sprint-1",
  workspace_id: "workspace-1",
  name: "Sprint2",
  start_date: "2026-12-01",
  end_date: "2026-12-10",
};

const taskA: SprintTask = {
  id: "task-a",
  workspace_id: "workspace-1",
  sprint_id: sprint.id,
  title: "Task A",
  status: "todo",
  started_at: "2026-12-02T00:00:00Z",
  due_date: "2026-12-05T00:00:00Z",
};

const taskB: SprintTask = {
  ...taskA,
  id: "task-b",
  title: "Task B",
  started_at: "2026-12-06T00:00:00Z",
  due_date: "2026-12-08T00:00:00Z",
  dependency_task_ids: [taskA.id],
};

afterEach(cleanup);

describe("GanttChart", () => {
  it("offers task creation and moving tasks between sprint headers", async () => {
    const onCreateTask = vi.fn();
    const onMoveTaskToSprint = vi.fn();
    const secondSprint = { ...sprint, id: "sprint-2", name: "Sprint 2" };
    render(
      <GanttChart
        sprints={[sprint, secondSprint]}
        tasks={[taskA]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={vi.fn()}
        onMoveSprint={vi.fn()}
        onResizeTask={vi.fn()}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={vi.fn()}
        onSetSprintSchedule={vi.fn()}
        onCreateTask={onCreateTask}
        onMoveTaskToSprint={onMoveTaskToSprint}
      />,
    );

    const chart = screen.getByRole("grid", { name: t("plan.chart_label") });
    expect(chart.classList.contains("rounded")).toBe(true);
    expect((chart as HTMLElement).style.borderRadius).toBe("4px");
    const createButton = screen.getByRole("button", {
      name: t("plan.create_task", { name: sprint.name }),
    });
    const toggleButton = screen.getByRole("button", {
      name: t("plan.sprint_toggle", { name: sprint.name }),
    });
    expect((createButton as HTMLElement).style.borderRadius).toBe("4px");
    expect((toggleButton as HTMLElement).style.borderRadius).toBe("4px");

    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.create_task", { name: sprint.name }),
      }),
    );
    expect(onCreateTask).toHaveBeenCalledWith(sprint);

    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.sprint_toggle", { name: sprint.name }),
      }),
    );
    const taskLink = await screen.findByRole("link", {
      name: t("plan.task_link", { title: taskA.title }),
    });
    const data = new Map<string, string>();
    const dataTransfer = {
      effectAllowed: "all",
      dropEffect: "none",
      setData: (type: string, value: string) => data.set(type, value),
      getData: (type: string) => data.get(type) ?? "",
    };
    fireEvent.dragStart(taskLink, { dataTransfer });
    fireEvent.drop(
      screen
        .getByRole("button", {
          name: t("plan.sprint_toggle", { name: secondSprint.name }),
        })
        .closest('[role="row"]')!,
      { dataTransfer },
    );
    expect(onMoveTaskToSprint).toHaveBeenCalledWith(taskA, secondSprint.id);
  });

  it("expands a sprint and moves task/sprint bars with keyboard", () => {
    const onMoveTask = vi.fn();
    const onMoveSprint = vi.fn();
    const onResizeTask = vi.fn();
    render(
      <GanttChart
        sprints={[sprint]}
        tasks={[taskA]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={onMoveTask}
        onMoveSprint={onMoveSprint}
        onResizeTask={onResizeTask}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={vi.fn()}
        onSetSprintSchedule={vi.fn()}
      />,
    );

    expect(
      screen.getByRole("grid", { name: t("plan.chart_label") }).parentElement
        ?.className,
    ).toContain("mx-auto");
    expect(screen.getAllByText(/(?:Dec|Des)/)[0]?.className).toContain(
      "justify-center",
    );

    expect(screen.queryByText(taskA.title)).toBeNull();
    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.sprint_toggle", { name: sprint.name }),
      }),
    );
    expect(screen.getByText(taskA.title)).toBeTruthy();
    expect(
      screen.getByLabelText(t("tasks.status.todo")),
    ).toBeTruthy();
    expect(
      screen.getByLabelText(t("tasks.status.todo")).className,
    ).toContain("mt-[0.35rem]");

    const sprintToggle = screen.getByRole("button", {
      name: t("plan.sprint_toggle", { name: sprint.name }),
    });
    expect(sprintToggle.querySelector("svg")?.getAttribute("aria-hidden")).toBe(
      "true",
    );
    const taskLabelRow = screen
      .getByText(taskA.title)
      .closest('[role="row"]');
    expect(taskLabelRow?.className).not.toContain("pl-12");
    expect(taskLabelRow?.className).toContain("sm:px-3");

    const taskBar = screen.getByRole("button", { name: /Task A:/ });
    expect(taskBar.className).toContain("z-10");
    expect(taskBar.className).toContain("h-7");
    expect(taskBar.className).toContain("bg-teal-500");
    fireEvent.keyDown(taskBar, { key: "ArrowRight" });
    expect(onMoveTask).toHaveBeenCalledWith(taskA, 1, "day", 7);

    fireEvent.keyDown(
      screen.getByRole("button", {
        name: t("plan.resize_end", { label: "Task A" }),
      }),
      { key: "ArrowRight" },
    );
    expect(onResizeTask).toHaveBeenCalledWith(
      taskA,
      "end",
      1,
      "day",
      7,
    );

    const sprintBar = screen.getByRole("button", { name: /Sprint2:/ });
    expect(sprintBar.className).toContain("z-10");
    expect(sprintBar.className).toContain("bg-indigo-500");
    fireEvent.keyDown(sprintBar, { key: "ArrowLeft" });
    expect(onMoveSprint).toHaveBeenCalledWith(sprint, -1, "day", 7);
  });

  it("shows no-schedule and no-task states", () => {
    const emptySprint = { ...sprint, start_date: null, end_date: null };
    render(
      <GanttChart
        sprints={[emptySprint]}
        tasks={[]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={vi.fn()}
        onMoveSprint={vi.fn()}
        onResizeTask={vi.fn()}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={vi.fn()}
        onSetSprintSchedule={vi.fn()}
      />,
    );

    expect(screen.getByRole("status")).toBeTruthy();
    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.sprint_toggle", { name: sprint.name }),
      }),
    );
    expect(screen.getByText(t("plan.no_tasks"))).toBeTruthy();
  });

  it("updates period labels when timeline scale changes", () => {
    render(
      <GanttChart
        sprints={[sprint]}
        tasks={[taskA]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={vi.fn()}
        onMoveSprint={vi.fn()}
        onResizeTask={vi.fn()}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={vi.fn()}
        onSetSprintSchedule={vi.fn()}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.scale_label"),
      }),
    );
    expect(
      screen.getByRole("menu", { name: t("plan.scale_label") }).className,
    ).toContain("!z-50");
    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: t("plan.scale_month"),
      }),
    );

    expect(screen.getByText("November 2026")).toBeTruthy();
    expect(screen.getByText("December 2026")).toBeTruthy();
  });

  it("renders only valid dependency arrows", () => {
    const { container, rerender } = render(
      <GanttChart
        sprints={[sprint]}
        tasks={[taskA, taskB]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={vi.fn()}
        onMoveSprint={vi.fn()}
        onResizeTask={vi.fn()}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={vi.fn()}
        onSetSprintSchedule={vi.fn()}
      />,
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.sprint_toggle", { name: sprint.name }),
      }),
    );
    expect(
      container.querySelector(
        'path[marker-end="url(#plan-dependency-arrow)"]',
      ),
    ).not.toBeNull();

    rerender(
      <GanttChart
        sprints={[sprint]}
        tasks={[
          { ...taskA, dependency_task_ids: [taskB.id] },
          { ...taskB, dependency_task_ids: [taskA.id] },
        ]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={vi.fn()}
        onMoveSprint={vi.fn()}
        onResizeTask={vi.fn()}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={vi.fn()}
        onSetSprintSchedule={vi.fn()}
      />,
    );
    expect(
      container.querySelector(
        'path[marker-end="url(#plan-dependency-arrow)"]',
      ),
    ).toBeNull();
  });

  it("selects start and end dates by dragging an empty timeline row", () => {
    const emptySprint = { ...sprint, start_date: null, end_date: null };
    const emptyTask = {
      ...taskA,
      started_at: null,
      due_date: null,
    };
    const onSetSprintSchedule = vi.fn();
    const onSetTaskSchedule = vi.fn();
    const { container } = render(
      <GanttChart
        sprints={[emptySprint]}
        tasks={[emptyTask]}
        username="owner@example.com"
        workspaceID="workspace-1"
        busy={false}
        onMoveTask={vi.fn()}
        onMoveSprint={vi.fn()}
        onResizeTask={vi.fn()}
        onResizeSprint={vi.fn()}
        onSetTaskSchedule={onSetTaskSchedule}
        onSetSprintSchedule={onSetSprintSchedule}
      />,
    );

    const sprintCell = container.querySelector(
      `[data-plan-selectable="${t("plan.select_sprint_schedule", {
        name: emptySprint.name,
      })}"]`,
    ) as HTMLElement;
    Object.defineProperty(sprintCell, "getBoundingClientRect", {
      value: () => ({ left: 0 }),
    });
    fireEvent.pointerDown(sprintCell, {
      clientX: 100,
      pointerId: 1,
      button: 0,
    });
    fireEvent.pointerUp(sprintCell, {
      clientX: 300,
      pointerId: 1,
      button: 0,
    });
    expect(onSetSprintSchedule).toHaveBeenCalledTimes(1);
    const sprintCall = onSetSprintSchedule.mock.calls[0];
    if (!sprintCall) throw new Error("missing sprint schedule call");
    const [, startDate, endDate] = sprintCall;
    expect(
      (new Date(endDate).getTime() - new Date(startDate).getTime()) /
        (24 * 60 * 60 * 1000),
    ).toBe(4);

    fireEvent.click(
      screen.getByRole("button", {
        name: t("plan.sprint_toggle", { name: emptySprint.name }),
      }),
    );
    const taskCell = container.querySelector(
      `[data-plan-selectable="${t("plan.select_task_schedule", {
        title: emptyTask.title,
      })}"]`,
    ) as HTMLElement;
    Object.defineProperty(taskCell, "getBoundingClientRect", {
      value: () => ({ left: 0 }),
    });
    fireEvent.pointerDown(taskCell, {
      clientX: 100,
      pointerId: 2,
      button: 0,
    });
    fireEvent.pointerUp(taskCell, {
      clientX: 300,
      pointerId: 2,
      button: 0,
    });
    expect(onSetTaskSchedule).toHaveBeenCalledTimes(1);
    const taskCall = onSetTaskSchedule.mock.calls[0];
    if (!taskCall) throw new Error("missing task schedule call");
    const [, startedAt, dueDate] = taskCall;
    expect(
      (new Date(dueDate).getTime() - new Date(startedAt).getTime()) /
        (24 * 60 * 60 * 1000),
    ).toBe(4);
  });
});
