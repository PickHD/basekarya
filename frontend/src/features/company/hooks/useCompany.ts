import { api } from "@/lib/axios";
import { getErrorMessage } from "@/lib/errors";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { CompanyProfile } from "@/features/company/types";
import { toast } from "sonner";

export const useCompanyProfile = () => {
  return useQuery({
    queryKey: ["company-profile"],
    queryFn: async () => {
      const { data } = await api.get<{ data: CompanyProfile }>(
        "/companies/profile",
      );

      return data.data;
    },
  });
};

export const useUpdateCompanyProfile = () => {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (formData: FormData) => {
      return await api.put("/companies/profile", formData);
    },
    onSuccess: () => {
      toast.success("Profil perusahaan berhasil diperbarui");
      queryClient.invalidateQueries({ queryKey: ["company-profile"] });
    },
    onError: (error: any) => {
      toast.error("Gagal menyimpan profil perusahaan", { description: getErrorMessage(error, "Gagal menyimpan profil perusahaan") });
    },
  });
};
