import {
  useMutation,
  useQuery,
  useQueryClient,
  useInfiniteQuery,
} from "@tanstack/react-query";
import type {
  ClockPayload,
  ClockResponse,
  TodayAttendanceResponse,
} from "@/features/attendance/types";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import { toast } from "sonner";

export const useClock = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (payload: ClockPayload) => {
      const { data } = await api.post<ClockResponse>(
        "/attendances/clock",
        payload,
      );

      return data;
    },

    onSuccess: (data) => {
      toast.success(data.message);

      queryClient.invalidateQueries({ queryKey: ["attendance-today"] });
    },

    onError: (error: any) => {
      toast.error("Absensi gagal", { description: getErrorMessage(error, "Gagal menyimpan absensi") });
    },
  });
};

export const useTodayAttendance = () => {
  return useQuery({
    queryKey: ["attendance-today"],
    queryFn: async () => {
      const { data } = await api.get<{ data: TodayAttendanceResponse }>(
        "/attendances/today",
      );
      return data.data;
    },
    retry: false,
  });
};

export const useAttendanceHistory = (month: number, year: number) => {
  return useInfiniteQuery({
    queryKey: ["attendance-history", month, year],
    queryFn: async ({ pageParam = "" }) => {
      const { data } = await api.get(
        `/attendances/history?month=${month}&year=${year}&cursor=${pageParam}&limit=10`,
      );

      return data;
    },
    initialPageParam: "",
    getNextPageParam: (lastPage) => {
      return lastPage.meta?.next_cursor || undefined;
    },
  });
};
