import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import { toast } from "sonner";
import type { UserProfile, PasswordPayload } from "@/features/user/types";

export const useProfile = () => {
  return useQuery({
    queryKey: ["profile"],
    queryFn: async () => {
      const { data } = await api.get<{ data: UserProfile }>("/users/me");

      return data.data;
    },
  });
};

export const useUpdateProfile = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (formData: FormData) => {
      return await api.put("/users/profile", formData);
    },
    onSuccess: () => {
      toast.success("Profile updated successfully");
      queryClient.invalidateQueries({ queryKey: ["profile"] });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan profil", { description: getErrorMessage(error, "Gagal menyimpan profil") });
    },
  });
};

export const useChangePassword = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (payload: PasswordPayload) => {
      return await api.put("/users/change-password", payload);
    },
    onSuccess: async () => {
      toast.success("Password changed successfully");

      await queryClient.invalidateQueries({ queryKey: ["profile"] });
    },
    onError: (error: any) => {
      toast.error("Gagal mengganti password", { description: getErrorMessage(error, "Gagal mengganti password") });
    },
  });
};
