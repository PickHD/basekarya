import { describe, it, expect, beforeEach, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { createQueryWrapper } from "@/test/utils";
import { ForgotPasswordForm } from "@/features/auth/components/ForgotPasswordForm";
import { VerifyOTPForm } from "@/features/auth/components/VerifyOTPForm";
import { ResetPasswordForm } from "@/features/auth/components/ResetPasswordForm";

vi.mock("@/lib/axios", () => ({ api: { post: vi.fn(), get: vi.fn() } }));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

import { api } from "@/lib/axios";
import { toast } from "sonner";

const email = "siti@example.com";
const post = api.post as ReturnType<typeof vi.fn>;

function renderAt(pathname: string, state?: Record<string, string>) {
  const { wrapper: Wrapper } = createQueryWrapper();
  render(
    <Wrapper>
      <MemoryRouter initialEntries={[{ pathname, state }]}>
        <Routes>
          <Route path="/forgot-password" element={<ForgotPasswordForm />} />
          <Route path="/verify-otp" element={<VerifyOTPForm />} />
          <Route path="/reset-password" element={<ResetPasswordForm />} />
          <Route path="/login" element={<p>login page</p>} />
        </Routes>
      </MemoryRouter>
    </Wrapper>,
  );
}

function submitEmail() {
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: email } });
  fireEvent.click(screen.getByRole("button", { name: "Kirim Kode OTP" }));
}

function enterCode(code: string) {
  screen.getAllByRole("textbox").forEach((input, i) => fireEvent.change(input, { target: { value: code[i] } }));
  fireEvent.click(screen.getByRole("button", { name: "Verifikasi" }));
}

describe("password reset", () => {
  beforeEach(() => vi.clearAllMocks());

  it("should send the email with every step", async () => {
    post.mockResolvedValue({ data: { data: { is_valid: true } } });
    renderAt("/forgot-password");

    submitEmail();
    await screen.findByText("Verifikasi OTP");
    enterCode("123456");
    await waitFor(() => expect(post).toHaveBeenLastCalledWith("/auth/verify-otp", { email, code: "123456" }));

    fireEvent.change(await screen.findByLabelText("Kata Sandi Baru"), { target: { value: "new-password" } });
    fireEvent.change(screen.getByLabelText("Konfirmasi Kata Sandi Baru"), { target: { value: "new-password" } });
    fireEvent.click(screen.getByRole("button", { name: /Reset|Simpan/ }));

    await screen.findByText("login page");
    expect(post).toHaveBeenLastCalledWith("/auth/reset-password", { email, code: "123456", password: "new-password" });
    expect((toast.success as ReturnType<typeof vi.fn>).mock.calls.map(([title]) => title)).toEqual([
      "Permintaan berhasil dikirim",
      "Kode OTP berhasil diverifikasi",
      "Kata sandi berhasil direset",
    ]);
  });

  it("should not claim that the email is registered", async () => {
    post.mockResolvedValue({ data: {} });
    renderAt("/forgot-password");

    submitEmail();

    await waitFor(() => expect(toast.success).toHaveBeenCalled());
    expect((toast.success as ReturnType<typeof vi.fn>).mock.calls[0][1].description).toMatch(/^Jika email terdaftar/);
  });

  it("should wait before offering a new code", () => {
    renderAt("/verify-otp", { email });

    expect(screen.getByRole("button", { name: /Kirim ulang dalam 60s/ })).toBeDisabled();
  });

  it("should explain that there were too many requests", async () => {
    post.mockRejectedValue({ response: { status: 429, data: { message: "Terlalu banyak permintaan OTP. Coba lagi nanti." } } });
    renderAt("/forgot-password");

    submitEmail();

    await waitFor(() => expect(toast.error).toHaveBeenCalled());
    expect((toast.error as ReturnType<typeof vi.fn>).mock.calls[0][1].description).toMatch(/^Terlalu banyak permintaan/);
  });

  it("should not open the last step without an email", () => {
    renderAt("/reset-password", { code: "123456" });

    expect(screen.getByText(/Sesi tidak valid/)).toBeInTheDocument();
  });
});
