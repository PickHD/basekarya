import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import type { BPJSRateConfig, BPJSRateConfigPayload } from "../types";
import type { ApiResponse } from "@/types/api";

export function useBpjsConfigs() {
  return useQuery({
    queryKey: ["bpjs-configs"],
    queryFn: async () => {
      const { data } = await api.get<ApiResponse<BPJSRateConfig[]>>("/admin/bpjs/configs");
      return data.data;
    },
  });
}

export function useBpjsConfigMutations() {
  const queryClient = useQueryClient();

  const createMutation = useMutation({
    mutationFn: async (payload: BPJSRateConfigPayload) => {
      return await api.post("/admin/bpjs/configs", payload);
    },
    onSuccess: () => {
      toast.success("Tarif BPJS berhasil ditambahkan");
      queryClient.invalidateQueries({ queryKey: ["bpjs-configs"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan", { description: getErrorMessage(error, "Gagal membuat tarif BPJS") });
    },
  });

  const updateMutation = useMutation({
    mutationFn: async ({ id, ...payload }: BPJSRateConfigPayload & { id: number }) => {
      return await api.put(`/admin/bpjs/configs/${id}`, payload);
    },
    onSuccess: () => {
      toast.success("Tarif BPJS berhasil diperbarui");
      queryClient.invalidateQueries({ queryKey: ["bpjs-configs"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan", { description: getErrorMessage(error, "Gagal mengubah tarif BPJS") });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: async (id: number) => {
      return await api.delete(`/admin/bpjs/configs/${id}`);
    },
    onSuccess: () => {
      toast.success("Tarif BPJS berhasil dihapus");
      queryClient.invalidateQueries({ queryKey: ["bpjs-configs"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menghapus", { description: getErrorMessage(error, "Gagal menghapus tarif BPJS") });
    },
  });

  return { createMutation, updateMutation, deleteMutation };
}
