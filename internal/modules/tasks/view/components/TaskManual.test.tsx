import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { t } from "../../../../modules/index/view/i18n";
import { TaskManual } from "./TaskManual";

describe("TaskManual", () => {
  it("renders the module-local Markdown manual", () => {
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
  });
});
