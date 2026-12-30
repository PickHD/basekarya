import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import type { TERBracket, TERBracketPayload, PTKPConfig, PTKPConfigPayload } from "../types";
import type { ApiResponse } from "@/types/api";

export function useTerBrackets(category: string) {
  return useQuery({
    queryKey: ["ter-brackets", category],
    queryFn: async () => {
      const { data } = await api.get<ApiResponse<TERBracket[]>>("/admin/tax/ter-brackets", {
        // The API returns 10 rows by default; a category has up to 44 brackets.
        params: { category, limit: 100 },
      });
      return data.data ?? [];
    },
  });
}

export function useTerBracketMutations() {
  const queryClient = useQueryClient();

  const createMutation = useMutation({
    mutationFn: async (payload: TERBracketPayload) => {
      return await api.post("/admin/tax/ter-brackets", payload);
    },
    onSuccess: () => {
      toast.success("Tarif TER berhasil ditambahkan");
      queryClient.invalidateQueries({ queryKey: ["ter-brackets"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan", { description: getErrorMessage(error, "Gagal membuat tarif TER") });
    },
  });

  const updateMutation = useMutation({
    mutationFn: async ({ id, ...payload }: TERBracketPayload & { id: number }) => {
      return await api.put(`/admin/tax/ter-brackets/${id}`, payload);
    },
    onSuccess: () => {
      toast.success("Tarif TER berhasil diperbarui");
      queryClient.invalidateQueries({ queryKey: ["ter-brackets"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan", { description: getErrorMessage(error, "Gagal mengubah tarif TER") });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: async (id: number) => {
      return await api.delete(`/admin/tax/ter-brackets/${id}`);
    },
    onSuccess: () => {
      toast.success("Tarif TER berhasil dihapus");
      queryClient.invalidateQueries({ queryKey: ["ter-brackets"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menghapus", { description: getErrorMessage(error, "Gagal menghapus tarif TER") });
    },
  });

  return { createMutation, updateMutation, deleteMutation };
}

export function usePtkpConfigs(year?: number) {
  return useQuery({
    queryKey: ["ptkp-configs", year],
    queryFn: async () => {
      const { data } = await api.get<ApiResponse<PTKPConfig[]>>("/admin/tax/ptkp-configs", {
        params: year ? { effective_year: year } : {},
      });
      return data.data ?? [];
    },
  });
}

export function usePtkpConfigMutations() {
  const queryClient = useQueryClient();

  const createMutation = useMutation({
    mutationFn: async (payload: PTKPConfigPayload) => {
      return await api.post("/admin/tax/ptkp-configs", payload);
    },
    onSuccess: () => {
      toast.success("PTKP berhasil ditambahkan");
      queryClient.invalidateQueries({ queryKey: ["ptkp-configs"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan", { description: getErrorMessage(error, "Gagal membuat PTKP") });
    },
  });

  const updateMutation = useMutation({
    mutationFn: async ({ id, ...payload }: PTKPConfigPayload & { id: number }) => {
      return await api.put(`/admin/tax/ptkp-configs/${id}`, payload);
    },
    onSuccess: () => {
      toast.success("PTKP berhasil diperbarui");
      queryClient.invalidateQueries({ queryKey: ["ptkp-configs"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan", { description: getErrorMessage(error, "Gagal mengubah PTKP") });
    },
  });

  const deleteMutation = useMutation({
    mutationFn: async (id: number) => {
      return await api.delete(`/admin/tax/ptkp-configs/${id}`);
    },
    onSuccess: () => {
      toast.success("PTKP berhasil dihapus");
      queryClient.invalidateQueries({ queryKey: ["ptkp-configs"], type: "active" });
    },
    onError: (error: any) => {
      toast.error("Gagal menghapus", { description: getErrorMessage(error, "Gagal menghapus PTKP") });
    },
  });

  return { createMutation, updateMutation, deleteMutation };
}
