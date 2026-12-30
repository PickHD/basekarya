import { beforeEach, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router-dom";
import { createQueryWrapper } from "@/test/utils";
import { LoginForm } from "@/features/auth/components/LoginForm";

vi.mock("@/lib/axios", () => ({ api: { post: vi.fn() } }));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn() } }));

import { api } from "@/lib/axios";
import { toast } from "sonner";

beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
});

it("should say once that the login is wrong", async () => {
  const message = "Username atau password salah";
  (api.post as ReturnType<typeof vi.fn>).mockRejectedValue({ response: { status: 401, data: { message, error: message } } });
  const { wrapper: Wrapper } = createQueryWrapper();
  render(<Wrapper><MemoryRouter><LoginForm /></MemoryRouter></Wrapper>);

  fireEvent.change(screen.getByLabelText(/Username/), { target: { value: "siti" } });
  fireEvent.change(screen.getByLabelText("Kata Sandi"), { target: { value: "wrong" } });
  fireEvent.click(screen.getByRole("button", { name: "Masuk" }));

  await waitFor(() => expect(toast.error).toHaveBeenCalled());
  expect(toast.error).toHaveBeenCalledExactlyOnceWith("Login gagal", { description: message });
  expect(screen.queryByText(message)).not.toBeInTheDocument();
});

it("should welcome the user in Indonesian", async () => {
  (api.post as ReturnType<typeof vi.fn>).mockResolvedValue({ data: { data: { token: "token" } } });
  const { wrapper: Wrapper } = createQueryWrapper();
  render(<Wrapper><MemoryRouter><LoginForm /></MemoryRouter></Wrapper>);

  fireEvent.change(screen.getByLabelText(/Username/), { target: { value: "siti" } });
  fireEvent.change(screen.getByLabelText("Kata Sandi"), { target: { value: "right" } });
  fireEvent.click(screen.getByRole("button", { name: "Masuk" }));

  await waitFor(() => expect(toast.success).toHaveBeenCalledExactlyOnceWith("Login berhasil"));
});
