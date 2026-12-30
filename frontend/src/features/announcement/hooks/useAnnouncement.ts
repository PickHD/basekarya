import { useMutation } from "@tanstack/react-query";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import { toast } from "sonner";
import type { CreateAnnouncementPayload, CreateAnnouncementResponse } from "@/features/announcement/types";

export const usePublishAnnouncement = () => {
  return useMutation({
    mutationFn: async (payload: CreateAnnouncementPayload) => {
      const { data } = await api.post<CreateAnnouncementResponse>(
        "/announcements/publish",
        payload
      );
      return data;
    },
    onSuccess: () => {
      toast.success("Pengumuman berhasil dikirim");
    },
    onError: (error: any) => {
      toast.error("Gagal", { description: getErrorMessage(error, "Gagal mempublish pengumuman") });
    },
  });
};
