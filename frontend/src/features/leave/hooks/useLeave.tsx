import type {
  ApplyLeavePayload,
  LeaveActionPayload,
  LeaveRequest,
  LeaveType,
  UseLeavesParams,
} from "@/features/leave/types";
import { api } from "@/lib/axios";
import { decisionLabel } from "@/lib/decision";
import { getErrorMessage } from "@/lib/errors";
import type { Meta } from "@/types/api";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { toast } from "sonner";

export const useLeaves = (params: UseLeavesParams) => {
  return useQuery({
    queryKey: ["leaves", params],
    queryFn: async () => {
      const { data } = await api.get<{ data: LeaveRequest[]; meta: Meta }>(
        "/leaves",
        { params },
      );

      return data;
    },
    placeholderData: (previousData) => previousData,
  });
};

export const useApplyLeave = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (payload: ApplyLeavePayload) => {
      const { data } = await api.post("/leaves/apply", payload);
      return data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["leaves"] });
      toast.success("Cuti berhasil diajukan");
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal mengajukan cuti"));
    },
  });
};

export const useLeaveAction = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      id,
      action,
      rejection_reason,
    }: LeaveActionPayload) => {
      const { data } = await api.put(`/leaves/${id}/action`, {
        action,
        rejection_reason,
      });

      return data;
    },
    onSuccess: (_, variables) => {
      queryClient.invalidateQueries({
        queryKey: ["leave", variables.id.toString()],
      });
      queryClient.invalidateQueries({ queryKey: ["leaves"] });

      toast.success(`Cuti berhasil ${decisionLabel(variables.action)}`);
    },
    onError: (error: any) => {
      toast.error(getErrorMessage(error, "Gagal memproses aksi"));
    },
  });
};

export const useLeaveDetail = (id: string) => {
  return useQuery({
    queryKey: ["leave", id],
    queryFn: async () => {
      const { data } = await api.get<{ data: LeaveRequest }>(`/leaves/${id}`);
      return data.data;
    },
    enabled: !!id,
  });
};

export const useLeaveTypes = () => {
  return useQuery({
    queryKey: ["leave-types"],
    queryFn: async () => {
      const { data } = await api.get<{ data: LeaveType[] }>("/masters/leaves/types");
      return data.data;
    },
    staleTime: 1000 * 60 * 60,
  });
};

export const useExportLeaves = () => {
  return useMutation({
    mutationFn: async (params: { status?: string; search?: string }) => {
      const response = await api.get("/leaves/export", {
        params,
        responseType: "blob",
      });
      return response.data;
    },
    onSuccess: (data) => {
      const url = window.URL.createObjectURL(new Blob([data]));
      const link = document.createElement("a");
      link.href = url;
      link.setAttribute("download", "leaves.xlsx");
      document.body.appendChild(link);
      link.click();
      link.parentNode?.removeChild(link);
    },
    onError: (error) => {
      toast.error(getErrorMessage(error, "Gagal mengunduh data"));
    },
  });
};
