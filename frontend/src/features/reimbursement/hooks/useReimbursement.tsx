import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type {
  CreateReimbursementPayload,
  ReimbursementActionPayload,
  ReimbursementFilter,
  Reimbursement,
} from "@/features/reimbursement/types";
import { api } from "@/lib/axios";
import { decisionLabel } from "@/lib/decision";
import { getErrorMessage } from "@/lib/errors";
import { useNavigate } from "react-router-dom";
import { toast } from "sonner";
import type { Meta } from "@/types/api";

export const useReimbursements = (filter: ReimbursementFilter) => {
  return useQuery({
    queryKey: ["reimbursements", filter],
    queryFn: async () => {
      const { data } = await api.get<{ data: Reimbursement[]; meta: Meta }>(
        "/reimbursements",
        { params: filter },
      );

      return data;
    },
    placeholderData: (prev) => prev,
  });
};

export const useReimbursement = (id: string) => {
  return useQuery({
    queryKey: ["reimbursement", id],
    queryFn: async () => {
      const { data } = await api.get<{ data: Reimbursement }>(
        `/reimbursements/${id}`,
      );

      return data.data;
    },
    enabled: !!id,
  });
};

export const useCreateReimbursement = () => {
  const queryClient = useQueryClient();
  const navigate = useNavigate();

  return useMutation({
    mutationFn: async (payload: CreateReimbursementPayload) => {
      const formData = new FormData();
      formData.append("title", payload.title);
      formData.append("description", payload.description);
      formData.append("amount", payload.amount.toString());
      formData.append("date", payload.date);
      if (payload.proof_file && payload.proof_file.length > 0) {
        formData.append("file", payload.proof_file[0]);
      }

      const { data } = await api.post("/reimbursements", formData);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["reimbursements"] });
      navigate("/reimbursement");
      toast.success("Reimbursement berhasil diajukan");
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Gagal mengajukan reimbursement"));
    },
  });
};

export const useReimbursementAction = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      id,
      action,
      rejection_reason,
    }: ReimbursementActionPayload) => {
      const { data } = await api.put(`/reimbursements/${id}/action`, {
        action,
        rejection_reason,
      });
      return data;
    },
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({
        queryKey: ["reimbursement", variables.id.toString()],
      });
      queryClient.invalidateQueries({ queryKey: ["reimbursements"] });

      toast.success(`Reimbursement berhasil ${decisionLabel(variables.action)}`);
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal memproses aksi"));
    },
  });
};

export const useExportReimbursements = () => {
  return useMutation({
    mutationFn: async (params: { status?: string; search?: string }) => {
      const response = await api.get("/reimbursements/export", {
        params,
        responseType: "blob",
      });
      return response.data;
    },
    onSuccess: (data) => {
      const url = window.URL.createObjectURL(new Blob([data]));
      const link = document.createElement("a");
      link.href = url;
      link.setAttribute("download", "reimbursements.xlsx");
      document.body.appendChild(link);
      link.click();
      link.parentNode?.removeChild(link);
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Gagal mengunduh data"));
    },
  });
};
