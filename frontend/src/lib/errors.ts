interface ErrorAnswer {
  status?: number;
  data?: {
    message?: unknown;
    error?: { errors?: { message: string }[] };
  };
}

const messagesByStatus: Record<number, string> = {
  403: "Anda tidak punya akses untuk melakukan ini.",
  404: "Data tidak ditemukan.",
  413: "File terlalu besar.",
  429: "Terlalu banyak permintaan. Tunggu beberapa saat, lalu coba lagi.",
};

/** What the user may read about a failed request, or the fallback if nothing is known. */
export const getErrorMessage = (error: unknown, fallback: string): string => {
  const { code, response } = (error ?? {}) as { code?: string; response?: ErrorAnswer };

  if (code === "ERR_NETWORK" || code === "ECONNABORTED" || code === "ETIMEDOUT") {
    return "Tidak bisa terhubung ke server. Periksa koneksi internet Anda.";
  }
  if (!response) return fallback;

  const { status = 0, data } = response;
  if (status >= 500) return "Terjadi gangguan di server. Coba lagi nanti.";

  const invalidFields = data?.error?.errors;
  if (Array.isArray(invalidFields) && invalidFields.length > 0) {
    return invalidFields.map((field) => field.message).join(", ");
  }
  // data is a string or a Blob when something else than the API answered, or for a download
  if (typeof data?.message === "string" && data.message) return data.message;

  return messagesByStatus[status] ?? fallback;
};
