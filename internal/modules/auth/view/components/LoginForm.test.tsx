import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { requestOTP, verifyOTP } from "../api";
import { LoginForm } from "./LoginForm";
import { t } from "../../../../modules/app/view/i18n";

vi.mock("../api", () => ({
  requestOTP: vi.fn(),
  verifyOTP: vi.fn(),
}));

describe("LoginForm", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it("requests an email code and completes sign-in with that code", async () => {
    vi.mocked(requestOTP).mockResolvedValue({ ok: true, dev_code: "483921" });
    vi.mocked(verifyOTP).mockResolvedValue({ user: { id: "user-1" } });
    const onSuccess = vi.fn();

    render(<LoginForm onSuccess={onSuccess} />);
    fireEvent.change(screen.getByLabelText(/email/i), {
      target: { value: "person@example.com" },
    });
    fireEvent.click(screen.getByRole("button", { name: /send sign-in code|kirim kode masuk/i }));

    await waitFor(() => expect(requestOTP).toHaveBeenCalledWith("person@example.com"));
    expect(await screen.findByText("483921")).toBeTruthy();

    fireEvent.change(screen.getByLabelText(/verification code|kode verifikasi/i), {
      target: { value: "483921" },
    });
    fireEvent.click(screen.getByRole("button", { name: /sign in|masuk/i }));

    await waitFor(() => expect(verifyOTP).toHaveBeenCalledWith("person@example.com", "483921"));
    expect(onSuccess).toHaveBeenCalledWith("person@example.com");
  });

  it("shows a clear capacity message when an OTP request is refused", async () => {
    vi.mocked(requestOTP).mockRejectedValue(new Error(t("err.capacity_full")));

    render(<LoginForm onSuccess={vi.fn()} />);
    fireEvent.change(screen.getByLabelText(/email/i), {
      target: { value: "person@example.com" },
    });
    fireEvent.click(screen.getByRole("button", { name: /send sign-in code|kirim kode masuk/i }));

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toBe(t("err.capacity_full"));
  });

  it("shows a clear capacity message when OTP verification is refused", async () => {
    vi.mocked(requestOTP).mockResolvedValue({ ok: true });
    vi.mocked(verifyOTP).mockRejectedValue(new Error(t("err.capacity_full")));

    render(<LoginForm onSuccess={vi.fn()} />);
    fireEvent.change(screen.getByLabelText(/email/i), {
      target: { value: "person@example.com" },
    });
    fireEvent.click(screen.getByRole("button", { name: /send sign-in code|kirim kode masuk/i }));
    fireEvent.change(await screen.findByLabelText(/verification code|kode verifikasi/i), {
      target: { value: "483921" },
    });
    fireEvent.click(screen.getByRole("button", { name: /sign in|masuk/i }));

    const alert = await screen.findByRole("alert");
    expect(alert.textContent).toBe(t("err.capacity_full"));
  });
});
