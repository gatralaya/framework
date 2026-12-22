import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { t } from "../../app/view/i18n";
import { AuthPage, LoginPage } from "./App";

afterEach(cleanup);

describe("AuthPage", () => {
  it("menampilkan skeleton sampai status sesi tersedia", () => {
    const { rerender } = render(<AuthPage user={null} loading />);

    expect(
      screen.getByRole("status", { name: t("auth.form.loading") }).getAttribute("aria-busy"),
    ).toBe("true");
    expect(screen.queryByLabelText(t("auth.form.email"))).toBeNull();

    rerender(<AuthPage user={null} loading={false} />);
    expect(screen.getByLabelText(t("auth.form.identifier"))).toBeTruthy();
  });
});

describe("LoginPage", () => {
  it("places the sign-in heading directly below the logo and above the form card", () => {
    const { container } = render(<LoginPage />);
    const logo = container.querySelector('main > div > a[aria-label="Gatra Framework"]');
    const heading = screen.getByRole("heading", { level: 1 });
    const card = container.querySelector(".card");

    expect(logo).not.toBeNull();
    expect(card).not.toBeNull();
    expect(logo?.nextElementSibling?.contains(heading)).toBe(true);
    expect(heading.closest(".card")).toBeNull();
    if (!logo || !card) return;
    expect(logo.compareDocumentPosition(card) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});
