import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/axios";
import { decisionLabel } from "@/lib/decision";
import { getErrorMessage } from "@/lib/errors";
import { toast } from "sonner";
import type {
  CreateRequisitionPayload,
  RequisitionActionPayload,
  UseRequisitionsParams,
} from "../types";

export const useRequisitions = (params: UseRequisitionsParams = {}) => {
  return useQuery({
    queryKey: ["requisitions", params],
    queryFn: async () => {
      const { data } = await api.get("/recruitments/requisitions", { params });
      return data;
    },
  });
};

export const useRequisitionDetail = (id: number | null) => {
  return useQuery({
    queryKey: ["requisitions", "detail", id],
    queryFn: async () => {
      const { data } = await api.get(`/recruitments/requisitions/${id}`);
      return data?.data ?? data;
    },
    enabled: !!id,
  });
};

export const useCreateRequisition = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (payload: CreateRequisitionPayload) => {
      const { data } = await api.post("/recruitments/requisitions", payload);
      return data;
    },
    onSuccess: () => {
      toast.success("Permintaan rekrutmen berhasil dibuat");
      queryClient.invalidateQueries({ queryKey: ["requisitions"] });
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal membuat permintaan rekrutmen"));
    },
  });
};

export const useSubmitRequisition = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: number) => {
      const { data } = await api.put(`/recruitments/requisitions/${id}/submit`);
      return data;
    },
    onSuccess: () => {
      toast.success("Permintaan rekrutmen berhasil diajukan");
      queryClient.invalidateQueries({ queryKey: ["requisitions"] });
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal mengajukan permintaan rekrutmen"));
    },
  });
};

export const useRequisitionAction = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, payload }: { id: number; payload: RequisitionActionPayload }) => {
      const { data } = await api.put(`/recruitments/requisitions/${id}/action`, payload);
      return data;
    },
    onSuccess: (_, { payload }) => {
      toast.success(`Permintaan rekrutmen berhasil ${decisionLabel(payload.action)}`);
      queryClient.invalidateQueries({ queryKey: ["requisitions"] });
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal memproses aksi"));
    },
  });
};

export const useCloseRequisition = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: number) => {
      const { data } = await api.put(`/recruitments/requisitions/${id}/close`);
      return data;
    },
    onSuccess: () => {
      toast.success("Permintaan rekrutmen berhasil ditutup");
      queryClient.invalidateQueries({ queryKey: ["requisitions"] });
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal menutup permintaan rekrutmen"));
    },
  });
};

export const useDeleteRequisition = () => {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: number) => {
      const { data } = await api.delete(`/recruitments/requisitions/${id}`);
      return data;
    },
    onSuccess: () => {
      toast.success("Permintaan rekrutmen berhasil dihapus");
      queryClient.invalidateQueries({ queryKey: ["requisitions"] });
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal menghapus permintaan rekrutmen"));
    },
  });
};
