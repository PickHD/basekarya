import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, renderHook, screen, waitFor } from "@testing-library/react";
import type { ComponentType } from "react";
import { MemoryRouter } from "react-router-dom";
import { createQueryWrapper } from "@/test/utils";
import { useDepartmentMutations } from "@/features/admin/hooks/useAdmin";
import { usePublishAnnouncement } from "@/features/announcement/hooks/useAnnouncement";
import { AssetAssignmentCreateDialog } from "@/features/asset/components/AssetAssignmentCreateDialog";
import { AssetCreateDialog } from "@/features/asset/components/AssetCreateDialog";
import { AssetDetailDialog } from "@/features/asset/components/AssetDetailDialog";
import {
  useCreateAssetCategory,
  useDeleteAsset,
  useDeleteAssetCategory,
  useUpdateAsset,
  useUpdateAssetCategory,
} from "@/features/asset/hooks/useAsset";
import { useBpjsConfigMutations } from "@/features/bpjs-config/hooks/useBpjsConfig";
import { FinanceTransactionCreateDialog } from "@/features/finance/components/FinanceTransactionCreateDialog";
import { LoanFormDialog } from "@/features/loan/components/LoanCreateDialog";
import { useUpdateWorkflowTasks } from "@/features/onboarding/hooks/useOnboarding";
import { useDeleteDraftPayroll } from "@/features/payroll/hooks/usePayroll";
import { useDeleteTaxOpeningBalance, useSaveTaxOpeningBalance } from "@/features/payroll/hooks/useTaxOpeningBalance";
import { usePtkpConfigMutations, useTerBracketMutations } from "@/features/pph21-config/hooks/usePph21Config";
import { ReimbursementFormDialog } from "@/features/reimbursement/components/ReimbursementCreateDialog";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));
vi.mock("sonner", () => ({ toast: { success: vi.fn(), error: vi.fn(), info: vi.fn() } }));

import { api } from "@/lib/axios";
import { toast } from "sonner";

const get = api.get as ReturnType<typeof vi.fn>;

beforeEach(() => {
  vi.clearAllMocks();
  for (const method of [api.post, api.put, api.delete]) {
    (method as ReturnType<typeof vi.fn>).mockResolvedValue({ data: { message: "ok" } });
  }
});

type Mutation = { mutateAsync: (variables: any) => Promise<unknown> };

const crud = (thing: string, useMutations: () => Record<"createMutation" | "updateMutation" | "deleteMutation", Mutation>) =>
  [
    [`${thing} berhasil ditambahkan`, () => useMutations().createMutation],
    [`${thing} berhasil diperbarui`, () => useMutations().updateMutation],
    [`${thing} berhasil dihapus`, () => useMutations().deleteMutation],
  ] as [string, () => Mutation][];

describe("a successful action says what happened", () => {
  it.each<[string, () => Mutation]>([
    ...crud("Departemen", useDepartmentMutations as any),
    ...crud("Tarif BPJS", useBpjsConfigMutations as any),
    ...crud("Tarif TER", useTerBracketMutations as any),
    ...crud("PTKP", usePtkpConfigMutations as any),
    ["Kategori aset berhasil dibuat", useCreateAssetCategory],
    ["Kategori aset berhasil diperbarui", useUpdateAssetCategory],
    ["Kategori aset berhasil dihapus", useDeleteAssetCategory],
    ["Aset berhasil diperbarui", useUpdateAsset],
    ["Aset berhasil dihapus", useDeleteAsset],
    ["Tugas onboarding berhasil diperbarui", useUpdateWorkflowTasks],
    ["Draft payroll berhasil dihapus", useDeleteDraftPayroll],
    ["Saldo awal PPh 21 berhasil disimpan", useSaveTaxOpeningBalance],
    ["Saldo awal PPh 21 berhasil dihapus", useDeleteTaxOpeningBalance],
    ["Pengumuman berhasil dikirim", usePublishAnnouncement],
  ])("%s", async (message, useMutation) => {
    const { wrapper } = createQueryWrapper();
    const { result } = renderHook(useMutation, { wrapper });

    await act(() => result.current.mutateAsync({ id: 1 }));

    expect(toast.success).toHaveBeenCalledExactlyOnceWith(message);
  });
});

const category = { id: 1, name: "Laptop", type: "INCOME" };
const asset = { id: 1, name: "ThinkPad", asset_category_id: 1, category, condition: "GOOD", status: "AVAILABLE" };

const fill = (name: string, value: string) =>
  fireEvent.change(document.querySelector(`[name="${name}"]`)!, { target: { value } });

const pick = async (option: RegExp) => {
  const select = Array.from(document.querySelectorAll("select")).find((element) =>
    Array.from(element.options).some((item) => option.test(item.text)),
  );
  const value = Array.from(select!.options).find((item) => option.test(item.text))!.value;
  fireEvent.change(select!, { target: { value } });
};

describe("a form says it once", () => {
  it.each<[string, ComponentType<any>, () => Promise<void> | void]>([
    ["Kasbon berhasil diajukan", LoanFormDialog, () => {
      fill("total_amount", "1000000");
      fill("installment_amount", "100000");
      fill("reason", "Biaya sekolah");
    }],
    ["Reimbursement berhasil diajukan", ReimbursementFormDialog, () => {
      fill("title", "Taksi");
      fill("amount", "50000");
      fill("date", "2026-01-15");
      const file = new File(["receipt"], "receipt.png", { type: "image/png" });
      fireEvent.change(document.querySelector('input[type="file"]')!, { target: { files: [file] } });
    }],
    ["Transaksi keuangan berhasil dibuat", FinanceTransactionCreateDialog, async () => {
      await screen.findByText(/Laptop/);
      await pick(/Pemasukan/);
      await pick(/Laptop/);
      fill("amount", "50000");
      fill("transaction_date", "2026-01-15");
    }],
    ["Aset berhasil dibuat", AssetCreateDialog, async () => {
      await waitFor(() => pick(/Laptop/));
      fill("name", "ThinkPad");
    }],
    ["Permintaan aset berhasil diajukan", AssetAssignmentCreateDialog, async () => {
      await waitFor(() => pick(/ThinkPad/));
      fill("purpose", "Kerja dari rumah");
    }],
    ["Aset berhasil diperbarui", AssetDetailDialog, async () => {
      await screen.findByRole("button", { name: "Simpan Perubahan" });
    }],
  ])("%s", async (message, Dialog, fillForm) => {
    get.mockImplementation(async (url: string) => ({ data: { data: /\/\d+$/.test(url) ? asset : /categor/.test(url) ? [category] : [asset] } }));
    const onOpenChange = vi.fn();
    const { wrapper: Wrapper } = createQueryWrapper();
    render(<Wrapper><MemoryRouter><Dialog open onOpenChange={onOpenChange} assetId={1} /></MemoryRouter></Wrapper>);

    await fillForm();
    fireEvent.submit(document.querySelector("form")!);

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(toast.success).toHaveBeenCalledExactlyOnceWith(message);
  });
});
