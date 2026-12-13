import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import {
  ArchiveRetentionForm,
  MobileArchiveRetentionMenu,
} from "./ArchiveRetentionForm";

describe("ArchiveRetentionForm", () => {
  it("renders the archive retention control without an outer border", () => {
    const { container } = render(
      <ArchiveRetentionForm
        settings={{ archive_after_days: 14 }}
        busy={false}
        onSaveSettings={vi.fn()}
      />,
    );

    const controlClassName = container.querySelector("div")?.className ?? "";
    expect(controlClassName).not.toContain("border");
    expect(controlClassName).not.toContain("px-");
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

    await waitFor(() => expect(onSaveSettings).toHaveBeenCalledWith(28));
    expect(screen.queryByRole("spinbutton")).toBeNull();
    expect(screen.queryByRole("button", { name: /Simpan|Save/i })).toBeNull();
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
    fireEvent.blur(customDays);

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

  it("menyediakan menu tiga titik dan menyimpan arsip preset di mobile", async () => {
    const onSaveSettings = vi.fn().mockResolvedValue(undefined);
    render(
      <MobileArchiveRetentionMenu
        settings={{ archive_after_days: 14 }}
        busy={false}
        onSaveSettings={onSaveSettings}
      />,
    );

    const trigger = screen.getByRole("button", {
      name: t("tasks.archive.retention_label"),
    });
    fireEvent.click(trigger);
    expect(screen.getByRole("menu").textContent).toContain(
      t("tasks.archive.retention_label"),
    );
    fireEvent.click(
      screen.getByRole("menuitemradio", {
        name: `28 ${t("tasks.archive.days")}`,
      }),
    );

    await waitFor(() => expect(onSaveSettings).toHaveBeenCalledWith(28));
  });
});
