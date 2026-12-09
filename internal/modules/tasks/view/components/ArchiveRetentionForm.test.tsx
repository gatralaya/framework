import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { ArchiveRetentionForm } from "./ArchiveRetentionForm";

describe("ArchiveRetentionForm", () => {
  it("renders the archive retention control without an outer border", () => {
    const { container } = render(
      <ArchiveRetentionForm
        settings={{ archive_after_days: 14 }}
        busy={false}
        onSaveSettings={vi.fn()}
      />,
    );

    const formClassName = container.querySelector("form")?.className ?? "";
    expect(formClassName).not.toContain("border");
    expect(formClassName).not.toContain("px-");
  });

  it("menyimpan pilihan durasi arsip preset", async () => {
    const onSaveSettings = vi.fn().mockResolvedValue(undefined);
    render(
      <ArchiveRetentionForm
        settings={{ archive_after_days: 14 }}
        busy={false}
        onSaveSettings={onSaveSettings}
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
      <ArchiveRetentionForm
        settings={{ archive_after_days: 14 }}
        busy={false}
        onSaveSettings={onSaveSettings}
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
      <ArchiveRetentionForm
        settings={{ archive_after_days: 35 }}
        busy={false}
        onSaveSettings={vi.fn()}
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
