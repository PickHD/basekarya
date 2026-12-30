import { describe, it, expect, beforeEach, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { PayrollGenerateDialog } from "@/features/payroll/components/PayrollGenerateDialog";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

vi.mock("sonner", () => ({
  toast: { success: vi.fn(), error: vi.fn() },
}));

import { api } from "@/lib/axios";
import { toast } from "sonner";

const post = api.post as ReturnType<typeof vi.fn>;
const result = (warnings: string[]) => ({
  data: { data: { success_count: 1, month: 12, year: 2026, warnings } },
});

function renderDialog() {
  const onOpenChange = vi.fn();
  const { wrapper } = createQueryWrapper();
  render(<PayrollGenerateDialog open onOpenChange={onOpenChange} />, { wrapper });
  fireEvent.click(screen.getByRole("button", { name: "Mulai Hitung" }));
  return onOpenChange;
}

describe("PayrollGenerateDialog", () => {
  beforeEach(() => vi.clearAllMocks());

  it("should close after a payroll without warnings", async () => {
    post.mockResolvedValue(result([]));

    const onOpenChange = renderDialog();

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(post.mock.calls[0][1]).not.toHaveProperty("allow_incomplete_year", true);
  });

  it("should list the missing months and continue only after confirmation", async () => {
    post.mockRejectedValueOnce({
      response: {
        status: 409,
        data: {
          message: "months without payroll",
          data: {
            employees: [
              { employee_id: 2, employee_name: "Budi", employee_nik: "EMP002", missing_months: [1, 2, 3, 6] },
            ],
          },
        },
      },
    });
    post.mockResolvedValueOnce(result([]));

    const onOpenChange = renderDialog();

    expect(await screen.findByText(/Budi/)).toBeInTheDocument();
    expect(screen.getByText(/Januari, Februari, Maret, Juni/)).toBeInTheDocument();
    expect(toast.error).not.toHaveBeenCalled();
    expect(onOpenChange).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Tetap Lanjutkan" }));

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(post).toHaveBeenLastCalledWith(
      "/payrolls/generate",
      expect.objectContaining({ allow_incomplete_year: true }),
    );
  });

  it("should keep warnings on screen", async () => {
    post.mockResolvedValue(result(["Siti left in August 2026"]));

    const onOpenChange = renderDialog();

    expect(await screen.findByText("Siti left in August 2026")).toBeInTheDocument();
    expect(onOpenChange).not.toHaveBeenCalled();
    expect(screen.queryByRole("button", { name: "Mulai Hitung" })).not.toBeInTheDocument();
  });

  it("should show the message of other errors", async () => {
    post.mockRejectedValue({
      response: { status: 422, data: { message: "no PTKP found for status TK/0 in 2027" } },
    });

    renderDialog();

    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith("no PTKP found for status TK/0 in 2027"),
    );
  });
});
