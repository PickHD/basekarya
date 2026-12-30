import { describe, it, expect, beforeEach, vi } from "vitest";
import { render, screen, within } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { PayrollDetailDialog } from "@/features/payroll/components/PayrollDetailDialog";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

import { api } from "@/lib/axios";

const baseSalary = { id: 1, payroll_id: 1, title: "Base Salary", type: "ALLOWANCE", amount: 5000000, is_employer_borne: false };
const employerJht = { id: 3, payroll_id: 1, title: "BPJS JHT (Employer)", type: "ALLOWANCE", amount: 185000, is_employer_borne: true };

function renderDialog(details: object[]) {
  (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({
    data: {
      data: {
        id: 1,
        employee_name: "Siti",
        employee_nik: "EMP001",
        period_date: "2026-01-01",
        created_at: "2026-01-31T00:00:00Z",
        total_allowance: 5000000,
        total_deduction: 0,
        net_salary: 5000000,
        status: "DRAFT",
        details,
      },
    },
  });
  const { wrapper } = createQueryWrapper();
  render(<PayrollDetailDialog payrollId={1} open onOpenChange={vi.fn()} />, { wrapper });
}

describe("PayrollDetailDialog", () => {
  beforeEach(() => vi.clearAllMocks());

  it("should list employer-paid lines apart from the earnings", async () => {
    renderDialog([baseSalary, employerJht]);

    const employerPaid = await screen.findByRole("region", { name: /ditanggung perusahaan/i });
    expect(within(employerPaid).getByText("BPJS JHT (Employer)")).toBeInTheDocument();
    expect(within(employerPaid).queryByText("Base Salary")).not.toBeInTheDocument();
    expect(screen.getAllByText("BPJS JHT (Employer)")).toHaveLength(1);
  });

  it("should hide the employer-paid section when there are no such lines", async () => {
    renderDialog([baseSalary]);

    expect(await screen.findByText("Base Salary")).toBeInTheDocument();
    expect(screen.queryByRole("region", { name: /ditanggung perusahaan/i })).not.toBeInTheDocument();
  });
});
