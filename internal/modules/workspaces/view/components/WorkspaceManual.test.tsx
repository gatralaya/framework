import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { t } from "../../../index/view/i18n";
import { WorkspaceManual } from "./WorkspaceManual";

describe("WorkspaceManual", () => {
  beforeEach(() => {
    document.cookie = "gatra_lang=id;path=/";
  });

  it("renders the Indonesian workspace manual", () => {
    render(<WorkspaceManual />);

    expect(
      screen.getByRole("region", { name: t("workspaces.manual.title") }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 1, name: "Panduan Workspace" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Daftar workspace" }),
    ).toBeTruthy();
  });

  it("renders the English workspace manual when English is selected", () => {
    document.cookie = "gatra_lang=en;path=/";

    render(<WorkspaceManual />);

    expect(
      screen.getByRole("heading", { level: 1, name: "Workspace Guide" }),
    ).toBeTruthy();
    expect(
      screen.getByRole("heading", { level: 2, name: "Workspace list" }),
    ).toBeTruthy();
  });
});
