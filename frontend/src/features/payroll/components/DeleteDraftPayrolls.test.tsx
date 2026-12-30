import { describe, it, expect, beforeEach, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { PayrollDetailDialog } from "@/features/payroll/components/PayrollDetailDialog";
import { DeleteDraftPayrollsDialog } from "@/features/payroll/components/DeleteDraftPayrollsDialog";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

vi.mock("sonner", () => ({
  toast: { success: vi.fn(), error: vi.fn(), info: vi.fn() },
}));

let permitted = true;
vi.mock("@/hooks/usePermissions", () => ({
  usePermissions: () => ({ hasPermission: () => permitted }),
}));

import { api } from "@/lib/axios";
import { toast } from "sonner";

const remove = api.delete as ReturnType<typeof vi.fn>;

beforeEach(() => {
  vi.clearAllMocks();
  permitted = true;
});

describe("PayrollDetailDialog delete", () => {
  function renderDetail(status: "DRAFT" | "PAID") {
    (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({
      data: {
        data: {
          id: 7,
          employee_name: "Siti",
          employee_nik: "EMP001",
          period_date: "2026-11-01",
          created_at: "2026-11-30T00:00:00Z",
          total_allowance: 1,
          total_deduction: 0,
          net_salary: 1,
          status,
          details: [],
        },
      },
    });
    const onOpenChange = vi.fn();
    const { wrapper } = createQueryWrapper();
    render(<PayrollDetailDialog payrollId={7} open onOpenChange={onOpenChange} />, { wrapper });
    return onOpenChange;
  }

  it("should delete a draft after confirmation", async () => {
    remove.mockResolvedValue({ data: {} });
    const onOpenChange = renderDetail("DRAFT");

    fireEvent.click(await screen.findByRole("button", { name: "Hapus Draft" }));
    expect(remove).not.toHaveBeenCalled();
    fireEvent.click(within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Hapus" }));

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(remove).toHaveBeenCalledWith("/payrolls/7");
  });

  it("should keep the payroll open and say why it was refused", async () => {
    remove.mockRejectedValue({ response: { data: { message: "settled in a later month" } } });
    const onOpenChange = renderDetail("DRAFT");

    fireEvent.click(await screen.findByRole("button", { name: "Hapus Draft" }));
    fireEvent.click(within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Hapus" }));

    await waitFor(() => expect(toast.error).toHaveBeenCalledWith("settled in a later month"));
    expect(onOpenChange).not.toHaveBeenCalled();
  });

  it("should not offer it for a paid payroll", async () => {
    renderDetail("PAID");

    expect(await screen.findByText("Siti")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Hapus Draft" })).not.toBeInTheDocument();
  });

  it("should not offer it without permission", async () => {
    permitted = false;
    renderDetail("DRAFT");

    expect(await screen.findByText("Siti")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Hapus Draft" })).not.toBeInTheDocument();
  });
});

describe("DeleteDraftPayrollsDialog", () => {
  function renderDialog() {
    const onOpenChange = vi.fn();
    const { wrapper } = createQueryWrapper();
    render(<DeleteDraftPayrollsDialog open onOpenChange={onOpenChange} month={11} year={2026} />, { wrapper });
    return onOpenChange;
  }

  it("should delete the drafts of the named month", async () => {
    remove.mockResolvedValue({ data: { data: { deleted_count: 3, warnings: [] } } });
    const onOpenChange = renderDialog();
    expect(screen.getByText(/November 2026/)).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Hapus Semua Draft" }));

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(remove).toHaveBeenCalledWith("/payrolls", { params: { month: 11, year: 2026 } });
    expect(toast.success).toHaveBeenCalledWith("3 draft payroll berhasil dihapus");
  });

  it("should list the drafts that were kept", async () => {
    remove.mockResolvedValue({ data: { data: { deleted_count: 1, warnings: ["Siti was kept"] } } });
    const onOpenChange = renderDialog();

    fireEvent.click(screen.getByRole("button", { name: "Hapus Semua Draft" }));

    expect(await screen.findByText("Siti was kept")).toBeInTheDocument();
    expect(onOpenChange).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: "Hapus Semua Draft" })).not.toBeInTheDocument();
  });
});
