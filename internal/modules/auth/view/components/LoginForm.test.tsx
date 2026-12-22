import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { requestOTP, setup, verifyOTP } from "../api";
import { LoginForm } from "./LoginForm";
import { t } from "../../../../modules/app/view/i18n";

vi.mock("../api", () => ({
  requestOTP: vi.fn(),
  setup: vi.fn(),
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

    render(<LoginForm onSuccess={onSuccess} tab="login" onTabChange={vi.fn()} />);
    fireEvent.change(screen.getByLabelText(/email/i), {
      target: { value: "person@example.com" },
    });
    fireEvent.click(screen.getByRole("button", { name: /send sign-in code|kirim kode masuk/i }));

    await waitFor(() => expect(requestOTP).toHaveBeenCalledWith({ email: "person@example.com" }));
    expect(await screen.findByText("483921")).toBeTruthy();

    fireEvent.change(screen.getByLabelText(/verification code|kode verifikasi/i), {
      target: { value: "483921" },
    });
    fireEvent.click(screen.getByRole("button", { name: /sign in|masuk/i }));

    await waitFor(() => expect(verifyOTP).toHaveBeenCalledWith({ email: "person@example.com", code: "483921" }));
    expect(onSuccess).toHaveBeenCalledWith("person@example.com");
  });

  it("shows a clear capacity message when an OTP request is refused", async () => {
    vi.mocked(requestOTP).mockRejectedValue(new Error(t("err.capacity_full")));

    render(<LoginForm onSuccess={vi.fn()} tab="login" onTabChange={vi.fn()} />);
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

    render(<LoginForm onSuccess={vi.fn()} tab="login" onTabChange={vi.fn()} />);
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

  it("sends a WhatsApp OTP during setup and only signs in after verifying it", async () => {
    vi.mocked(setup).mockResolvedValue({ ok: true, dev_code: "291847" });
    vi.mocked(verifyOTP).mockResolvedValue({ user: { id: "user-2" } });
    const onSuccess = vi.fn();

    render(<LoginForm onSuccess={onSuccess} tab="setup" onTabChange={vi.fn()} />);
    fireEvent.change(screen.getByLabelText(/username/i), {
      target: { value: "budi" },
    });
    fireEvent.change(screen.getByLabelText(/whatsapp|nomor whatsapp/i), {
      target: { value: "6281234567890" },
    });
    fireEvent.click(screen.getByRole("button", { name: /send whatsapp code|kirim kode whatsapp/i }));

    await waitFor(() =>
      expect(setup).toHaveBeenCalledWith({
        username: "budi",
        phone: "6281234567890",
        email: undefined,
      }),
    );
    expect(await screen.findByText("291847")).toBeTruthy();
    expect(onSuccess).not.toHaveBeenCalled();
    expect(verifyOTP).not.toHaveBeenCalled();

    fireEvent.change(screen.getByLabelText(/verification code|kode verifikasi/i), {
      target: { value: "291847" },
    });
    fireEvent.click(screen.getByRole("button", { name: /sign in|masuk/i }));

    await waitFor(() =>
      expect(verifyOTP).toHaveBeenCalledWith({ username: "budi", code: "291847" }),
    );
    expect(onSuccess).toHaveBeenCalledWith("budi");
  });

  it("lets the user return to setup details from the OTP step", async () => {
    vi.mocked(setup).mockResolvedValue({ ok: true, dev_code: "112233" });
    vi.mocked(verifyOTP).mockResolvedValue({ user: { id: "user-3" } });
    const onSuccess = vi.fn();

    render(<LoginForm onSuccess={onSuccess} tab="setup" onTabChange={vi.fn()} />);
    fireEvent.change(screen.getByLabelText(/username/i), {
      target: { value: "budi" },
    });
    fireEvent.change(screen.getByLabelText(/whatsapp|nomor whatsapp/i), {
      target: { value: "6281234567890" },
    });
    fireEvent.click(screen.getByRole("button", { name: /send whatsapp code|kirim kode whatsapp/i }));
    await screen.findByText("112233");

    fireEvent.click(screen.getByRole("button", { name: /change|ganti/i }));
    expect(await screen.findByLabelText(/username/i)).toBeTruthy();
    expect(onSuccess).not.toHaveBeenCalled();
  });
});
