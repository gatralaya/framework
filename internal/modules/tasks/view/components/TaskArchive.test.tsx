import { render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { TaskArchive } from "./TaskArchive";

describe("TaskArchive", () => {
  it("menampilkan skeleton arsip saat data masih dimuat", () => {
    render(
      <TaskArchive
        items={[]}
        loading
        busy={false}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    const skeleton = screen.getByRole("status", {
      name: t("auth.form.loading"),
    });
    expect(skeleton.getAttribute("aria-busy")).toBe("true");
    expect(skeleton.querySelector('[aria-hidden="true"]')).not.toBeNull();
    expect(skeleton.querySelector(".animate-pulse")).toBeNull();
    expect(screen.queryByText(t("tasks.archive.empty"))).toBeNull();
  });

  it("menampilkan pesan kosong saat tidak ada task terarsip", () => {
    render(
      <TaskArchive
        items={[]}
        loading={false}
        busy={false}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    expect(screen.getByText(t("tasks.archive.empty"))).toBeTruthy();
  });
});
