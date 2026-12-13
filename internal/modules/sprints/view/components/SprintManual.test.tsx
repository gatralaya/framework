import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { t } from "../../../index/view/i18n";
import { SprintManual } from "./SprintManual";

describe("SprintManual", () => {
  beforeEach(() => {
    document.cookie = "gatra_lang=id;path=/";
  });

  it("renders the Indonesian Sprints manual", () => {
    render(<SprintManual />);
    expect(
      screen.getByRole("region", { name: t("sprints.manual.title") }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 1, name: "Sprint" }),
    ).toBeTruthy();
  });

  it("renders the English Sprints manual", () => {
    document.cookie = "gatra_lang=en;path=/";
    render(<SprintManual />);
    expect(
      screen.getByRole("heading", { level: 1, name: "Sprints" }),
    ).toBeTruthy();
  });
});
