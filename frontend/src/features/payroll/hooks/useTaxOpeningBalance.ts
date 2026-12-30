import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type {
  EmployeeTaxOpeningBalance,
  TaxOpeningBalancePayload,
} from "@/features/payroll/types";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import { toast } from "sonner";

const URL = "/payrolls/tax-opening-balances";
const QUERY_KEY = "tax-opening-balances";

export const useTaxOpeningBalances = (year: number, enabled: boolean) => {
  return useQuery({
    queryKey: [QUERY_KEY, year],
    queryFn: async () => {
      const { data } = await api.get<{ data: EmployeeTaxOpeningBalance[] }>(
        URL,
        { params: { year } },
      );
      return data.data;
    },
    enabled,
  });
};

export const useSaveTaxOpeningBalance = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (payload: TaxOpeningBalancePayload) => {
      await api.put(URL, payload);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QUERY_KEY] });
      toast.success("Saldo awal PPh 21 berhasil disimpan");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal menyimpan saldo awal"));
    },
  });
};

export const useDeleteTaxOpeningBalance = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ employeeId, year }: { employeeId: number; year: number }) => {
      await api.delete(`${URL}/${employeeId}`, { params: { year } });
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: [QUERY_KEY] });
      toast.success("Saldo awal PPh 21 berhasil dihapus");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal menghapus saldo awal"));
    },
  });
};
