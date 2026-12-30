import { afterEach, describe, expect, it, vi } from "vitest";
import { payrollYears } from "@/features/payroll/lib";

describe("payrollYears", () => {
  afterEach(() => vi.useRealTimers());

  it("should run from 2024 through the coming year", () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date(2026, 11, 30));

    expect(payrollYears()).toEqual([2024, 2025, 2026, 2027]);
  });
});
