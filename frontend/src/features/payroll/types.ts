export interface PayrollDetail {
  id: number;
  payroll_id: number;
  title: string;
  type: "ALLOWANCE" | "DEDUCTION";
  amount: number;
  is_employer_borne: boolean;
}

export interface Payroll {
  id: number;
  employee_id: number;
  employee_name: string;
  employee_nik: string;
  employee_bank_number?: string;
  employee_bank_name?: string;
  employee_bank_account_holder?: string;
  period_date: string;
  base_salary: string;
  total_allowance: number;
  total_deduction: number;
  net_salary: number;
  status: "DRAFT" | "PAID";
  created_at: string;
  details?: PayrollDetail[];
}

export interface GeneratePayrollPayload {
  month: number;
  year: number;
  allow_incomplete_year?: boolean;
}

export interface GeneratePayrollResult {
  success_count: number;
  month: number;
  year: number;
  warnings: string[];
}

export interface DeleteDraftsResult {
  deleted_count: number;
  warnings: string[];
}

export interface IncompleteTaxYear {
  employee_id: number;
  employee_name: string;
  employee_nik: string;
  missing_months: number[];
}

export interface TaxOpeningBalancePayload {
  employee_id: number;
  year: number;
  from_month: number;
  until_month: number;
  taxable_gross: number;
  pension_contribution: number;
  pph21_amount: number;
}

export interface EmployeeTaxOpeningBalance {
  employee_id: number;
  employee_name: string;
  employee_nik: string;
  balance: TaxOpeningBalancePayload | null;
}

export interface PayrollFilter {
  page: number;
  limit: number;
  month?: number;
  year?: number;
  search?: string;
}
