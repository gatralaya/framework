import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { TaskManual } from "./TaskManual";

describe("TaskManual", () => {
  beforeEach(() => {
    document.cookie = "gatra_lang=id;path=/";
  });

  it("renders the Indonesian manual by default", () => {
    render(<TaskManual />);

    expect(
      screen.getByRole("region", { name: t("tasks.manual.title") }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 1, name: "Panduan Tasks" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Memilih tampilan" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Mencari tugas" }),
    ).toBeTruthy();
  });

  it("renders the English manual when English is selected", () => {
    document.cookie = "gatra_lang=en;path=/";

    render(<TaskManual />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Tasks Guide" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Choosing a view" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Searching tasks" }),
    ).toBeTruthy();
  });
});
