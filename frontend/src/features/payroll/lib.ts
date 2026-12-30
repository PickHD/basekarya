const FIRST_PAYROLL_YEAR = 2024;

/** Years offered in payroll forms, including the coming one. */
export function payrollYears(): number[] {
  const last = new Date().getFullYear() + 1;
  return Array.from(
    { length: last - FIRST_PAYROLL_YEAR + 1 },
    (_, i) => FIRST_PAYROLL_YEAR + i,
  );
}

export function monthName(month: number): string {
  return new Date(2000, month - 1).toLocaleString("id-ID", { month: "long" });
}
