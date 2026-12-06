import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { TaskArchive } from "./TaskArchive";

describe("TaskArchive", () => {
  it("menampilkan skeleton arsip saat data masih dimuat", () => {
    render(
      <TaskArchive
        items={[]}
        settings={{ archive_after_days: 7 }}
        loading
        busy={false}
        onSaveSettings={vi.fn()}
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

  it("menyimpan pilihan durasi arsip preset", async () => {
    const onSaveSettings = vi.fn().mockResolvedValue(undefined);
    render(
      <TaskArchive
        items={[]}
        settings={{ archive_after_days: 14 }}
        loading={false}
        busy={false}
        onSaveSettings={onSaveSettings}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    const retention = screen.getByRole("button", {
      name: t("tasks.archive.retention_label"),
    });
    expect(retention.textContent).toContain("14");
    fireEvent.click(retention);
    expect(screen.getByRole("menu").className).toContain("right-0");
    expect(
      screen.getByRole("menuitemradio", { name: "28" }).className,
    ).toContain("justify-end");
    fireEvent.click(screen.getByRole("menuitemradio", { name: "28" }));
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.archive.save_settings") }),
    );

    await waitFor(() => expect(onSaveSettings).toHaveBeenCalledWith(28));
    expect(screen.queryByRole("spinbutton")).toBeNull();
  });

  it("menampilkan input custom dan menyimpan durasi bebas", async () => {
    const onSaveSettings = vi.fn().mockResolvedValue(undefined);
    render(
      <TaskArchive
        items={[]}
        settings={{ archive_after_days: 14 }}
        loading={false}
        busy={false}
        onSaveSettings={onSaveSettings}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.archive.retention_label"),
      }),
    );
    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: t("tasks.archive.custom"),
      }),
    );
    const customDays = screen.getByRole("spinbutton", {
      name: t("tasks.archive.custom_days_aria"),
    });
    expect(customDays).toHaveProperty("value", "14");
    fireEvent.change(customDays, { target: { value: "35" } });
    fireEvent.click(
      screen.getByRole("button", { name: t("tasks.archive.save_settings") }),
    );

    await waitFor(() => expect(onSaveSettings).toHaveBeenCalledWith(35));
  });

  it("keeps an existing non-preset retention in custom mode", () => {
    render(
      <TaskArchive
        items={[]}
        settings={{ archive_after_days: 35 }}
        loading={false}
        busy={false}
        onSaveSettings={vi.fn()}
        onRestore={vi.fn()}
        onDelete={vi.fn()}
      />,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: t("tasks.archive.retention_label"),
      }),
    );
    expect(
      screen.getByRole("spinbutton", {
        name: t("tasks.archive.custom_days_aria"),
      }),
    ).toHaveProperty("value", "35");
  });
});
