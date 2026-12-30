import { AxiosError, AxiosHeaders, type AxiosResponse } from "axios";
import { describe, expect, it } from "vitest";
import { getErrorMessage } from "./errors";

const answered = (status: number, data?: unknown) =>
  new AxiosError("Request failed", undefined, undefined, undefined, {
    status, data, statusText: "", headers: {}, config: { headers: new AxiosHeaders() },
  } as AxiosResponse);

describe("getErrorMessage", () => {
  it.each([
    ["the message of the server", answered(409, { message: "Nama role sudah dipakai" }), "Nama role sudah dipakai"],
    [
      "every invalid field",
      answered(400, {
        message: "Permintaan tidak valid",
        error: { message: "Validation failed", errors: [{ field: "nik", message: "NIK wajib diisi" }, { field: "email", message: "Format email tidak valid" }] },
      }),
      "NIK wajib diisi, Format email tidak valid",
    ],
    ["no connection", new AxiosError("Network Error", "ERR_NETWORK"), "Tidak bisa terhubung ke server. Periksa koneksi internet Anda."],
    ["a server failure", answered(500, { message: "dial tcp 10.0.0.1:3306" }), "Terjadi gangguan di server. Coba lagi nanti."],
    ["a gateway failure with an HTML page", answered(502, "<html>Bad Gateway</html>"), "Terjadi gangguan di server. Coba lagi nanti."],
    ["a refused upload with an HTML page", answered(413, "<html>Too Large</html>"), "File terlalu besar."],
    ["a refused download, whose body is a Blob", answered(403, new Blob(["{}"])), "Anda tidak punya akses untuk melakukan ini."],
    ["another status without a message", answered(400, {}), "Gagal menyimpan"],
    ["a cancelled request", new AxiosError("canceled", "ERR_CANCELED"), "Gagal menyimpan"],
    ["an error in the page itself", new TypeError("x is undefined"), "Gagal menyimpan"],
    ["nothing", undefined, "Gagal menyimpan"],
  ])("describes %s", (_, error, message) => {
    expect(getErrorMessage(error, "Gagal menyimpan")).toBe(message);
  });
});
