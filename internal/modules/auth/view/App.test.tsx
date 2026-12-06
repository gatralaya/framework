import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { t } from "../../index/view/i18n";
import { AuthPage } from "./App";

afterEach(cleanup);

describe("AuthPage", () => {
  it("menampilkan skeleton sampai status sesi tersedia", () => {
    const { rerender } = render(<AuthPage user={null} loading />);

    expect(
      screen.getByRole("status", { name: t("auth.form.loading") }).getAttribute("aria-busy"),
    ).toBe("true");
    expect(screen.queryByLabelText(t("auth.form.email"))).toBeNull();

    rerender(<AuthPage user={null} loading={false} />);
    expect(screen.getByLabelText(t("auth.form.email"))).toBeTruthy();
  });
});
