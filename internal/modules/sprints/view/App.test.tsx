import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { SprintsApp } from "./App";
import { t } from "../../app/view/i18n";

const api = vi.hoisted(() => ({
  assignTask: vi.fn(),
  assignTaskMember: vi.fn(),
  createSprint: vi.fn(),
  deleteSprint: vi.fn(),
  listOverview: vi.fn(),
  listTaskGroups: vi.fn(),
  listWorkspaceMembers: vi.fn(),
  listWorkspaces: vi.fn(),
  updateSprint: vi.fn(),
}));

const showModalDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "showModal",
);
const closeDescriptor = Object.getOwnPropertyDescriptor(
  HTMLDialogElement.prototype,
  "close",
);

vi.mock("./api", () => api);
vi.mock("../../../components/user-menu", () => ({
  useCurrentUser: () => [
    { id: "owner-id", email: "owner@example.com" },
    vi.fn(),
    false,
  ],
  UserMenu: () => null,
}));

const workspace = {
  id: "workspace-1",
  name: "Workspace",
  type: "personal" as const,
  role: "owner" as const,
};
const sprint = {
  id: "sprint-1",
  workspace_id: workspace.id,
  name: "Sprint One",
  start_date: null,
  end_date: null,
  created_at: "",
  updated_at: "",
};
const otherSprint = {
  ...sprint,
  id: "sprint-2",
  name: "Sprint Two",
};
const task = {
  id: "task-1",
  workspace_id: workspace.id,
  title: "Backlog task",
  details: "",
  status: "todo",
};
const inProgressBacklogTask = {
  ...task,
  id: "task-in-progress",
  title: "In-progress backlog task",
  status: "in_progress",
};
const assignedTask = { ...task, sprint_id: sprint.id };
const member = {
  id: "member-1",
  email: "member@example.com",
  role: "member" as const,
  joined_at: "",
};
const taskGroups = [
  {
    id: "todo",
    workspace_id: workspace.id,
    name: "To do",
    position: 0,
    is_done: false,
    is_default: true,
    created_at: "",
    updated_at: "",
  },
  {
    id: "in_progress",
    workspace_id: workspace.id,
    name: "In progress",
    position: 1,
    is_done: false,
    is_default: true,
    created_at: "",
    updated_at: "",
  },
  {
    id: "done",
    workspace_id: workspace.id,
    name: "Done",
    position: 2,
    is_done: true,
    is_default: true,
    created_at: "",
    updated_at: "",
  },
];

function stubTaskCreation(title: string) {
  const fetchMock = vi.fn().mockResolvedValue({
    ok: true,
    json: async () => ({
      task: { ...task, id: "task-2", title },
    }),
  });
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function createDataTransfer() {
  return {
    data: new Map<string, string>(),
    setData(type: string, value: string) {
      this.data.set(type, value);
    },
    getData(type: string) {
      return this.data.get(type) ?? "";
    },
    effectAllowed: "all",
    dropEffect: "none",
  };
}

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
  vi.clearAllMocks();
  api.listWorkspaces.mockResolvedValue({ workspaces: [workspace] });
  api.listWorkspaceMembers.mockResolvedValue({ members: [member] });
  api.listTaskGroups.mockResolvedValue({ groups: taskGroups });
  api.listOverview.mockResolvedValue({
    sprints: [sprint],
    tasks: [task],
    workspace,
  });
  api.assignTask.mockResolvedValue({});
  api.assignTaskMember.mockResolvedValue({
    task: { ...task, assignee: { id: member.id, email: member.email } },
  });
  window.history.replaceState(
    null,
    "",
    `/${workspace.id}/sprints?workspace=${workspace.id}`,
  );
});

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
  if (showModalDescriptor) {
    Object.defineProperty(
      HTMLDialogElement.prototype,
      "showModal",
      showModalDescriptor,
    );
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  }
  if (closeDescriptor) {
    Object.defineProperty(
      HTMLDialogElement.prototype,
      "close",
      closeDescriptor,
    );
  } else {
    Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  }
  window.history.replaceState(null, "", "/");
});

describe("SprintsApp", () => {
  it("creates and edits sprints through shared forms while preserving sprint fields", async () => {
    render(<SprintsApp />);

    const createForm = await screen.findByRole("form", {
      name: t("sprints.create"),
    });
    expect(createForm.className).toContain(
      "grid-cols-[repeat(auto-fit,minmax(min(100%,14rem),1fr))]",
    );
    const createName = within(createForm).getByRole("textbox", {
      name: t("sprints.name_placeholder"),
    }) as HTMLInputElement;
    expect(createName.maxLength).toBe(80);
    expect(
      (within(createForm).getByRole("button", {
        name: t("sprints.create"),
      }) as HTMLButtonElement).disabled,
    ).toBe(true);

    fireEvent.change(createName, { target: { value: "Release sprint" } });
    fireEvent.change(
      within(createForm).getByLabelText(t("sprints.start_date")),
      { target: { value: "2026-12-10" } },
    );
    fireEvent.change(
      within(createForm).getByLabelText(t("sprints.end_date")),
      { target: { value: "2026-12-20" } },
    );
    fireEvent.submit(createForm);

    await waitFor(() =>
      expect(api.createSprint).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        "Release sprint",
        "2026-12-10",
        "2026-12-20",
      ),
    );

    await screen.findByRole("heading", { name: sprint.name });
    fireEvent.click(screen.getByRole("button", { name: t("sprints.edit") }));
    const editForm = screen.getByRole("form", { name: t("sprints.save") });
    fireEvent.change(
      within(editForm).getByRole("textbox", {
        name: t("sprints.name_placeholder"),
      }),
      { target: { value: "Sprint One Updated" } },
    );
    fireEvent.change(
      within(editForm).getByLabelText(t("sprints.start_date")),
      { target: { value: "2026-12-11" } },
    );
    fireEvent.change(
      within(editForm).getByLabelText(t("sprints.end_date")),
      { target: { value: "2026-12-21" } },
    );
    fireEvent.submit(editForm);

    await waitFor(() =>
      expect(api.updateSprint).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        sprint.id,
        "Sprint One Updated",
        "2026-12-11",
        "2026-12-21",
      ),
    );
  });

  it("shows a sprint skeleton while the default workspace and overview load", async () => {
    window.history.replaceState(null, "", "/root@gatralaya.com/sprints");
    let resolveWorkspaces!: (value: { workspaces: (typeof workspace)[] }) => void;
    let resolveOverview!: (value: {
      sprints: (typeof sprint)[];
      tasks: (typeof task)[];
      workspace: typeof workspace;
    }) => void;
    api.listWorkspaces.mockReturnValue(
      new Promise((resolve) => {
        resolveWorkspaces = resolve;
      }),
    );
    api.listOverview.mockReturnValue(
      new Promise((resolve) => {
        resolveOverview = resolve;
      }),
    );

    render(<SprintsApp />);

    const skeleton = screen.getByRole("status", {
      name: t("sprints.loading"),
    });
    expect(skeleton.getAttribute("aria-busy")).toBe("true");
    expect(skeleton.querySelector('[aria-hidden="true"]')).not.toBeNull();
    expect(skeleton.querySelectorAll("section")).toHaveLength(3);
    for (const section of skeleton.querySelectorAll("section")) {
      expect(section.classList.contains("rounded")).toBe(true);
      expect((section as HTMLElement).style.borderRadius).toBe("4px");
    }
    expect(api.listOverview).not.toHaveBeenCalled();

    await act(async () => {
      resolveWorkspaces({ workspaces: [workspace] });
    });
    await waitFor(() => expect(api.listOverview).toHaveBeenCalled());
    expect(
      screen.getByRole("status", { name: t("sprints.loading") }),
    ).toBeTruthy();

    await act(async () => {
      resolveOverview({ sprints: [sprint], tasks: [task], workspace });
    });
    expect(
      await screen.findByRole("heading", { name: sprint.name }),
    ).toBeTruthy();
    expect(
      screen.queryByRole("status", { name: t("sprints.loading") }),
    ).toBeNull();
  });

  it("uses the shared empty collection state when the workspace has no sprints", async () => {
    api.listOverview.mockResolvedValue({
      sprints: [],
      tasks: [],
      workspace,
    });

    render(<SprintsApp />);

    const empty = await screen.findByText(t("sprints.empty"));
    expect(empty.closest('[role="status"]')).toBeTruthy();
  });

  it("loads the workspace selected in the URL", async () => {
    api.listWorkspaces.mockResolvedValue({
      workspaces: [
        workspace,
        {
          ...workspace,
          id: "workspace-2",
          name: "Second Workspace",
          type: "shared" as const,
        },
      ],
    });
    const { rerender } = render(
      <SprintsApp search={`?workspace=${workspace.id}`} />,
    );

    await screen.findByRole("heading", { name: sprint.name });
    expect(screen.queryByTitle("Second Workspace")).toBeNull();
    rerender(<SprintsApp search="?workspace=workspace-2" />);

    await waitFor(() => {
      expect(api.listOverview).toHaveBeenLastCalledWith(
        "owner@example.com",
        "workspace-2",
      );
    });
  });

  it("shows Tabler icons beside the sprint edit and delete buttons", async () => {
    render(<SprintsApp />);

    const sprintSection = (await screen.findByRole("heading", {
      name: sprint.name,
    })).closest("section")!;
    for (const label of [t("sprints.edit"), t("sprints.delete")]) {
      const button = within(sprintSection).getByRole("button", {
        name: label,
      });
      expect(button.querySelector("svg")?.getAttribute("aria-hidden")).toBe(
        "true",
      );
    }
  });

  it("creates a task in the selected workspace from the backlog composer", async () => {
    const fetchMock = stubTaskCreation("New backlog task");
    render(<SprintsApp />);

    const backlog = (await screen.findByRole("heading", {
      name: t("sprints.backlog"),
    })).closest("section")!;
    fireEvent.click(
      within(backlog).getByRole("button", { name: t("tasks.create_task") }),
    );
    expect(
      await screen.findByRole("dialog", {
        name: t("tasks.add_to_status", {
          status: t("tasks.status.todo"),
        }),
      }),
    ).toBeTruthy();
    fireEvent.change(
      screen.getByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "New backlog task" } },
    );
    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/tasks",
        expect.objectContaining({ method: "POST", credentials: "include" }),
      );
    });
    const request = fetchMock.mock.calls[0]?.[1] as RequestInit;
    expect(JSON.parse(String(request.body))).toMatchObject({
      title: "New backlog task",
      status: "todo",
      workspace_id: workspace.id,
    });
    expect(await screen.findByText("New backlog task")).toBeTruthy();
  });

  it("creates a task directly in the sprint from its header button", async () => {
    const fetchMock = stubTaskCreation("New sprint task");
    render(<SprintsApp />);

    const sprintSection = (await screen.findByRole("heading", {
      name: sprint.name,
    })).closest("section")!;
    fireEvent.click(
      within(sprintSection).getByRole("button", {
        name: t("tasks.create_task"),
      }),
    );
    await screen.findByRole("dialog", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    fireEvent.change(
      screen.getByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "New sprint task" } },
    );
    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    await waitFor(() => {
      expect(fetchMock).toHaveBeenCalledWith(
        "/owner@example.com/api/tasks",
        expect.objectContaining({ method: "POST" }),
      );
      expect(api.assignTask).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        "task-2",
        sprint.id,
      );
    });
    expect(
      await within(
        screen.getByRole("heading", { name: sprint.name }).closest("section")!,
      ).findByText("New sprint task"),
    ).toBeTruthy();
  });

  it("keeps a created task in Backlog and reports when sprint assignment fails", async () => {
    stubTaskCreation("Unassigned after failure");
    api.assignTask.mockRejectedValue(new Error("network error"));
    render(<SprintsApp />);

    const sprintSection = (await screen.findByRole("heading", {
      name: sprint.name,
    })).closest("section")!;
    fireEvent.click(
      within(sprintSection).getByRole("button", {
        name: t("tasks.create_task"),
      }),
    );
    await screen.findByRole("dialog", {
      name: t("tasks.add_to_status", {
        status: t("tasks.status.todo"),
      }),
    });
    fireEvent.change(
      screen.getByRole("textbox", { name: t("tasks.title_label") }),
      { target: { value: "Unassigned after failure" } },
    );
    fireEvent.click(screen.getByRole("button", { name: t("tasks.add") }));

    expect((await screen.findByRole("alert")).textContent).toBe(
      t("sprints.task_created_assign_failed"),
    );
    const backlog = (await screen.findByRole("heading", {
      name: t("sprints.backlog"),
    })).closest("section")!;
    expect(within(backlog).getByText("Unassigned after failure")).toBeTruthy();
    expect(
      within(
        screen.getByRole("heading", { name: sprint.name }).closest("section")!,
      ).queryByText("Unassigned after failure"),
    ).toBeNull();
  });

  it("shows only Todo tasks in Backlog and keeps their status read-only", async () => {
    api.listOverview.mockResolvedValue({
      sprints: [sprint],
      tasks: [task, inProgressBacklogTask],
      workspace,
    });
    render(<SprintsApp />);

    const backlog = (await screen.findByRole("heading", {
      name: t("sprints.backlog"),
    })).closest("section")!;
    const taskRow = within(backlog).getByText(task.title).closest("li")!;
    expect(
      within(taskRow).getByText(t("tasks.status.short.todo")),
    ).toBeTruthy();
    expect(
      within(taskRow).queryByRole("button", {
        name: t("tasks.move_status", { title: task.title }),
      }),
    ).toBeNull();
    expect(
      within(backlog).queryByText(inProgressBacklogTask.title),
    ).toBeNull();
    expect(screen.queryByText(inProgressBacklogTask.title)).toBeNull();
  });

  it("shows sprint task status without a status-change dropdown", async () => {
    api.listOverview.mockResolvedValue({
      sprints: [sprint],
      tasks: [assignedTask],
      workspace,
    });
    render(<SprintsApp />);

    const sprintSection = (await screen.findByRole("heading", {
      name: sprint.name,
    })).closest("section")!;
    const taskRow = within(sprintSection).getByText(task.title).closest("li")!;
    expect(
      within(taskRow).getByText(t("tasks.status.short.todo")),
    ).toBeTruthy();
    expect(
      within(taskRow).queryByRole("button", {
        name: t("tasks.move_status", { title: task.title }),
      }),
    ).toBeNull();
  });

  it("shows an unassigned avatar menu and assigns a workspace member", async () => {
    render(<SprintsApp />);

    const unassignedLabel = t("tasks.assignment.none");
    const trigger = await screen.findByRole("button", {
      name: t("tasks.assignment.change", { assignee: unassignedLabel }),
    });
    expect(trigger.querySelector('[role="img"]')?.getAttribute("aria-label"))
      .toBe(unassignedLabel);

    fireEvent.click(trigger);
    fireEvent.click(
      screen.getByRole("menuitemradio", { name: member.email }),
    );

    await waitFor(() => {
      expect(api.assignTaskMember).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        task.id,
        member.id,
      );
    });
    expect(
      await screen.findByRole("button", {
        name: t("tasks.assignment.change", { assignee: member.email }),
      }),
    ).toBeTruthy();
  });

  it("moves a backlog task into a sprint when dropped on it", async () => {
    render(<SprintsApp />);

    const taskTitle = await screen.findByText(task.title);
    const dragSource = taskTitle.closest("[draggable]");
    const sprintSection = screen.getByRole("heading", {
      name: sprint.name,
    }).closest("section");
    expect(dragSource?.getAttribute("draggable")).toBe("true");
    expect(dragSource?.querySelector("svg")?.getAttribute("aria-hidden")).toBe(
      "true",
    );
    expect(screen.getByRole("button", {
      name: t("sprints.assign_task", { title: task.title }),
    })).toBeTruthy();

    const dataTransfer = createDataTransfer();

    fireEvent.dragStart(dragSource!, { dataTransfer });
    fireEvent.dragOver(sprintSection!, { dataTransfer });
    fireEvent.drop(sprintSection!, { dataTransfer });

    await waitFor(() => {
      expect(api.assignTask).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        task.id,
        sprint.id,
      );
    });
  });

  it("moves a task from one sprint to another when dropped there", async () => {
    api.listOverview.mockResolvedValue({
      sprints: [sprint, otherSprint],
      tasks: [assignedTask],
      workspace,
    });
    render(<SprintsApp />);

    const dragSource = (await screen.findByText(task.title)).closest(
      "[draggable]",
    )!;
    const targetSprint = (await screen.findByRole("heading", {
      name: otherSprint.name,
    })).closest("section")!;
    const dataTransfer = createDataTransfer();
    fireEvent.dragStart(dragSource, { dataTransfer });
    fireEvent.dragOver(targetSprint, { dataTransfer });
    fireEvent.drop(targetSprint, { dataTransfer });

    await waitFor(() => {
      expect(api.assignTask).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        task.id,
        otherSprint.id,
      );
    });
  });

  it("returns a sprint task to Backlog when dropped there", async () => {
    api.listOverview.mockResolvedValue({
      sprints: [sprint],
      tasks: [assignedTask],
      workspace,
    });
    render(<SprintsApp />);

    const dragSource = (await screen.findByText(task.title)).closest(
      "[draggable]",
    )!;
    const backlog = (await screen.findByRole("heading", {
      name: t("sprints.backlog"),
    })).closest("section")!;
    const dataTransfer = createDataTransfer();
    fireEvent.dragStart(dragSource, { dataTransfer });
    fireEvent.dragOver(backlog, { dataTransfer });
    fireEvent.drop(backlog, { dataTransfer });

    await waitFor(() => {
      expect(api.assignTask).toHaveBeenCalledWith(
        "owner@example.com",
        workspace.id,
        task.id,
        null,
      );
    });
  });
});
