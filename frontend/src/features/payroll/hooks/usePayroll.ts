import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type {
  DeleteDraftsResult,
  GeneratePayrollPayload,
  GeneratePayrollResult,
  IncompleteTaxYear,
  Payroll,
  PayrollFilter,
} from "@/features/payroll/types";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import { toast } from "sonner";
import type { Meta } from "@/types/api";

export const usePayrolls = (filter: PayrollFilter) => {
  return useQuery({
    queryKey: ["payrolls", filter],
    queryFn: async () => {
      const { data } = await api.get<{ data: Payroll[]; meta: Meta }>(
        "/payrolls",
        { params: filter },
      );

      return data;
    },
    placeholderData: (prev) => prev,
  });
};

export const usePayroll = (id: string | number | null) => {
  return useQuery({
    queryKey: ["payroll", id],
    queryFn: async () => {
      const { data } = await api.get<{ data: Payroll }>(
        `/payrolls/${id}`,
      );

      return data.data;
    },
    enabled: !!id,
  });
};

/** Employees whose tax year has gaps, or undefined when the error is something else. */
export const getIncompleteTaxYears = (error: any): IncompleteTaxYear[] | undefined =>
  error?.response?.status === 409
    ? error.response.data?.data?.employees
    : undefined;

export const useGeneratePayroll = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (payload: GeneratePayrollPayload) => {
      const { data } = await api.post<{ data: GeneratePayrollResult | null }>(
        "/payrolls/generate",
        payload,
      );
      return data;
    },
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ["payrolls"] });
      toast.success(
        `${data.data?.success_count ?? 0} slip gaji berhasil dibuat`,
      );
    },
    onError: (error: any) => {
      // the dialog asks for confirmation instead
      if (getIncompleteTaxYears(error)) return;
      toast.error(getErrorMessage(error, "Gagal generate payroll"));
    },
  });
};

export const downloadPayslip = async (id: number, filename: string) => {
  try {
    const response = await api.get(`/payrolls/${id}/download`, {
      responseType: "blob",
    });

    const url = window.URL.createObjectURL(new Blob([response.data]));

    const link = document.createElement("a");
    link.href = url;
    link.setAttribute("download", filename);
    document.body.appendChild(link);
    link.click();

    link.remove();
    window.URL.revokeObjectURL(url);
  } catch (error) {
    console.error("Download failed", error);
    toast.error(getErrorMessage(error, "Gagal mengunduh slip gaji"));
  }
};

export const useMarkAsPaid = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (id: number) => {
      const { data } = await api.put(`/payrolls/${id}/status`, id);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["payrolls"] });
      queryClient.invalidateQueries({ queryKey: ["payroll"] });
      toast.success("Status payroll berhasil diubah menjadi PAID");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal mengubah status"));
    },
  });
};

export const useDeleteDraftPayroll = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (id: number) => {
      await api.delete(`/payrolls/${id}`);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["payrolls"] });
      toast.success("Draft payroll berhasil dihapus");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal menghapus draft payroll"));
    },
  });
};

export const useDeleteDraftPayrolls = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (period: { month: number; year: number }) => {
      const { data } = await api.delete<{ data: DeleteDraftsResult }>(
        "/payrolls",
        { params: period },
      );
      return data.data;
    },
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: ["payrolls"] });
      if (result.deleted_count > 0) {
        toast.success(`${result.deleted_count} draft payroll berhasil dihapus`);
      } else if (result.warnings.length === 0) {
        toast.info("Tidak ada draft payroll pada periode ini");
      }
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal menghapus draft payroll"));
    },
  });
};

export const useSendPayslipEmail = () => {
  return useMutation({
    mutationFn: async (id: number) => {
      const { data } = await api.post(`/payrolls/${id}/send-email`, id);
      return data;
    },
    onSuccess: () => {
      toast.success("Email slip gaji sedang dikirim");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal mengirim email"));
    },
  });
};
