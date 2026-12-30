import { describe, it, expect, beforeEach, vi } from "vitest";
import { renderHook, waitFor } from "@testing-library/react";
import { createQueryWrapper } from "@/test/utils";
import { useTerBrackets } from "@/features/pph21-config/hooks/usePph21Config";

vi.mock("@/lib/axios", () => ({
  api: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}));

import { api } from "@/lib/axios";

describe("useTerBrackets", () => {
  beforeEach(() => vi.clearAllMocks());

  it("should request more than the default page of 10 so a full category is listed", async () => {
    const brackets = [{ id: 1, category: "B", bracket_number: 1 }];
    (api.get as ReturnType<typeof vi.fn>).mockResolvedValue({ data: { data: brackets } });

    const { wrapper } = createQueryWrapper();
    const { result } = renderHook(() => useTerBrackets("B"), { wrapper });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(api.get).toHaveBeenCalledWith("/admin/tax/ter-brackets", {
      params: { category: "B", limit: 100 },
    });
    expect(result.current.data).toEqual(brackets);
  });
});
