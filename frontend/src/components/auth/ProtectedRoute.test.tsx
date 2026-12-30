import { render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { beforeEach, expect, it, vi } from "vitest";
import { ProtectedRoute } from "@/components/auth/ProtectedRoute";
import { createQueryWrapper } from "@/test/utils";

vi.mock("@/lib/axios", () => ({ api: { get: vi.fn() } }));

import { api } from "@/lib/axios";

function openDashboard(error: unknown) {
  (api.get as ReturnType<typeof vi.fn>).mockRejectedValue(error);
  const { wrapper: Wrapper } = createQueryWrapper();
  render(
    <Wrapper>
      <MemoryRouter initialEntries={["/dashboard"]}>
        <Routes>
          <Route path="/dashboard" element={<ProtectedRoute><p>dashboard</p></ProtectedRoute>} />
          <Route path="/login" element={<p>login page</p>} />
        </Routes>
      </MemoryRouter>
    </Wrapper>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  localStorage.clear();
});

// The login page sends a user with a token back, so a redirect would never end.
it("should not send the user to the login page when the server cannot be reached", async () => {
  localStorage.setItem("token", `header.${btoa("{}")}.signature`);

  openDashboard({ code: "ERR_NETWORK" });

  expect(await screen.findByRole("button", { name: "Coba lagi" })).toBeInTheDocument();
  expect(screen.getByText(/Tidak bisa terhubung ke server/)).toBeInTheDocument();
  expect(screen.queryByText("login page")).not.toBeInTheDocument();
});

it("should send the user to the login page without a token", async () => {
  openDashboard({ response: { status: 401 } });

  expect(await screen.findByText("login page")).toBeInTheDocument();
});
