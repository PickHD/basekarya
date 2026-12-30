import type {
  CreateLoanPayload,
  Loan,
  LoanFilter,
} from "@/features/loan/types";
import { api } from "@/lib/axios";
import { decisionLabel } from "@/lib/decision";
import { getErrorMessage } from "@/lib/errors";
import type { Meta } from "@/types/api";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { LoanActionPayload } from "../types";
import { toast } from "sonner";

export const useLoans = (filter: LoanFilter) => {
  return useQuery({
    queryKey: ["loans", filter],
    queryFn: async () => {
      const { data } = await api.get<{ data: Loan[]; meta: Meta }>("/loans", {
        params: filter,
      });

      return data;
    },

    placeholderData: (prev) => prev,
  });
};

export const useLoan = (id: string) => {
  return useQuery({
    queryKey: ["loan", id],
    queryFn: async () => {
      const { data } = await api.get<{ data: Loan }>(`/loans/${id}`);

      return data.data;
    },
    enabled: !!id,
  });
};

export const useCreateLoan = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (payload: CreateLoanPayload) => {
      const { data } = await api.post("/loans", payload);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["loans"] });
      toast.success("Kasbon berhasil diajukan");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal mengajukan kasbon"));
    },
  });
};

export const useLoanAction = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({ id, action, rejection_reason }: LoanActionPayload) => {
      const { data } = await api.put(`/loans/${id}/action`, {
        action,
        rejection_reason,
      });

      return data;
    },
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({
        queryKey: ["loan", variables.id.toString()],
      });
      queryClient.invalidateQueries({ queryKey: ["loans"] });

      toast.success(`Kasbon berhasil ${decisionLabel(variables.action)}`);
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal memproses aksi"));
    },
  });
};

export const useExportLoans = () => {
  return useMutation({
    mutationFn: async (params: { status?: string; search?: string }) => {
      const response = await api.get("/loans/export", {
        params,
        responseType: "blob",
      });
      return response.data;
    },
    onSuccess: (data) => {
      const url = window.URL.createObjectURL(new Blob([data]));
      const link = document.createElement("a");
      link.href = url;
      link.setAttribute("download", "loans.xlsx");
      document.body.appendChild(link);
      link.click();
      link.parentNode?.removeChild(link);
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Gagal mengunduh data"));
    },
  });
};
