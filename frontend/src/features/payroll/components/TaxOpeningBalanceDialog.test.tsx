import { describe, it, expect, beforeEach, vi } from "vitest";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { TaxOpeningBalanceDialog } from "@/features/payroll/components/TaxOpeningBalanceDialog";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

vi.mock("sonner", () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}));

import { api } from "@/lib/axios";
import { toast } from "sonner";

const year = new Date().getFullYear();
const budiBalance = {
  employee_id: 2,
  year,
  from_month: 1,
  until_month: 6,
  taxable_gross: 54000000,
  pension_contribution: 1500000,
  pph21_amount: 900000,
};

function renderDialog() {
  (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({
    data: {
      data: [
        { employee_id: 1, employee_name: "Siti", employee_nik: "EMP001", balance: null },
        { employee_id: 2, employee_name: "Budi", employee_nik: "EMP002", balance: budiBalance },
      ],
    },
  });
  const { wrapper } = createQueryWrapper();
  render(<TaxOpeningBalanceDialog open onOpenChange={vi.fn()} />, { wrapper });
}

const row = async (name: string) => (await screen.findByText(name)).closest("tr") as HTMLElement;

describe("TaxOpeningBalanceDialog", () => {
  beforeEach(() => vi.clearAllMocks());

  it("should list the balance of every employee", async () => {
    renderDialog();

    expect(within(await row("Siti")).getByText("Belum diisi")).toBeInTheDocument();
    const budi = await row("Budi");
    expect(within(budi).getByText(/Januari.*Juni/)).toBeInTheDocument();
    expect(within(budi).getByText(/54\.000\.000/)).toBeInTheDocument();
    expect(api.get).toHaveBeenCalledWith("/payrolls/tax-opening-balances", { params: { year } });
  });

  it("should save a new balance", async () => {
    (api.put as ReturnType<typeof vi.fn>).mockResolvedValue({ data: {} });
    renderDialog();
    fireEvent.click(within(await row("Siti")).getByRole("button", { name: "Isi" }));

    fireEvent.change(screen.getByLabelText("Sampai bulan"), { target: { value: "3" } });
    fireEvent.change(screen.getByLabelText(/Penghasilan bruto/), { target: { value: "30.000.000" } });
    fireEvent.change(screen.getByLabelText(/JHT dan JP/), { target: { value: "0" } });
    fireEvent.change(screen.getByLabelText(/PPh 21 yang sudah dipotong/), { target: { value: "150000" } });
    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));

    await waitFor(() =>
      expect(api.put).toHaveBeenCalledWith("/payrolls/tax-opening-balances", {
        employee_id: 1,
        year,
        from_month: 1,
        until_month: 3,
        taxable_gross: 30000000,
        pension_contribution: 0,
        pph21_amount: 150000,
      }),
    );
    await waitFor(() => expect(screen.queryByLabelText("Sampai bulan")).not.toBeInTheDocument());
  });

  it("should not save while an amount is empty", async () => {
    renderDialog();
    fireEvent.click(within(await row("Siti")).getByRole("button", { name: "Isi" }));

    fireEvent.change(screen.getByLabelText(/Penghasilan bruto/), { target: { value: "30000000" } });

    expect(screen.getByRole("button", { name: "Simpan" })).toBeDisabled();
  });

  it("should start from the stored values and keep the form open when refused", async () => {
    (api.put as ReturnType<typeof vi.fn>).mockRejectedValue({
      response: { data: { message: "June 2026 already has a payroll" } },
    });
    renderDialog();
    fireEvent.click(within(await row("Budi")).getByRole("button", { name: "Ubah" }));
    expect(screen.getByLabelText(/Penghasilan bruto/)).toHaveValue("54.000.000");

    fireEvent.click(screen.getByRole("button", { name: "Simpan" }));

    await waitFor(() => expect(toast.error).toHaveBeenCalledWith("June 2026 already has a payroll"));
    expect(api.put).toHaveBeenCalledWith("/payrolls/tax-opening-balances", budiBalance);
    expect(screen.getByLabelText("Sampai bulan")).toBeInTheDocument();
  });

  it("should delete a balance after confirmation", async () => {
    (api.delete as ReturnType<typeof vi.fn>).mockResolvedValue({ data: {} });
    renderDialog();
    fireEvent.click(within(await row("Budi")).getByRole("button", { name: "Hapus" }));
    expect(api.delete).not.toHaveBeenCalled();

    fireEvent.click(within(await screen.findByRole("alertdialog")).getByRole("button", { name: "Hapus" }));

    await waitFor(() =>
      expect(api.delete).toHaveBeenCalledWith("/payrolls/tax-opening-balances/2", { params: { year } }),
    );
  });
});
