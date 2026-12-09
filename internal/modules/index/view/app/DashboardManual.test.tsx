import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { t } from "../i18n";
import { DashboardManual } from "./DashboardManual";

describe("DashboardManual", () => {
  beforeEach(() => {
    document.cookie = "gatra_lang=id;path=/";
  });

  it("renders the Indonesian dashboard manual", () => {
    render(<DashboardManual />);

    expect(
      screen.getByRole("region", { name: t("index.manual.title") }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 1, name: "Panduan Dasbor" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Membuka modul" }),
    ).toBeTruthy();
  });

  it("renders the English dashboard manual", () => {
    document.cookie = "gatra_lang=en;path=/";

    render(<DashboardManual />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Dashboard Guide" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Open a module" }),
    ).toBeTruthy();
  });
});
