import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { requestOTP, verifyOTP } from "../api";
import { LoginForm } from "./LoginForm";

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
});
