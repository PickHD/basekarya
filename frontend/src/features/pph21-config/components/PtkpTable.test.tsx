import { describe, it, expect, beforeEach, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { PtkpTable } from "@/features/pph21-config/components/PtkpTable";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

import { api } from "@/lib/axios";

function logIn(isPlatformAdmin: boolean) {
  const claims = {
    permissions: ["VIEW_TAX_CONFIG", "MANAGE_TAX_CONFIG"],
    is_platform_admin: isPlatformAdmin,
  };
  localStorage.setItem("token", `${btoa("{}")}.${btoa(JSON.stringify(claims))}.x`);
}

describe("PtkpTable", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({
      data: { data: [{ id: 1, code: "TK/0", annual_amount: 54000000, effective_year: 2016 }] },
    });
  });

  it("should let platform admins edit", async () => {
    logIn(true);
    render(<PtkpTable />, { wrapper: createQueryWrapper().wrapper });

    expect(await screen.findAllByRole("button", { name: "Edit TK/0" })).not.toHaveLength(0);
  });

  it("should be read-only for companies", async () => {
    logIn(false);
    render(<PtkpTable />, { wrapper: createQueryWrapper().wrapper });

    expect(await screen.findAllByText("TK/0")).not.toHaveLength(0);
    expect(screen.queryAllByRole("button")).toHaveLength(0);
    expect(screen.queryByText("Actions")).not.toBeInTheDocument();
    expect(screen.getByText(/managed by the platform/)).toBeInTheDocument();
  });
});
