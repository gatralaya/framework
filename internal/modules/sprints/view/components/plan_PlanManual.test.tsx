import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { t } from "../../../app/view/i18n";
import { PlanManual } from "./plan_PlanManual";

describe("PlanManual", () => {
  beforeEach(() => {
    document.cookie = "gatra_lang=id;path=/";
  });

  it("renders the Indonesian Plan manual", () => {
    render(<PlanManual />);
    expect(
      screen.getByRole("region", { name: t("plan.manual.title") }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 1, name: "Plan" }),
    ).toBeTruthy();
  });

  it("renders the English Plan manual", () => {
    document.cookie = "gatra_lang=en;path=/";
    render(<PlanManual />);
    expect(
      screen.getByRole("heading", { level: 1, name: "Plan" }),
    ).toBeTruthy();
  });
});
