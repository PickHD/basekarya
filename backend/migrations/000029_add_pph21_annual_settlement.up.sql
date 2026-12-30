-- The PPh 21 of an employee's last month is settled over the whole year
ALTER TABLE employees
  ADD COLUMN last_working_date DATE NULL;

-- Tax figures of each payroll, summed up when the year is settled
ALTER TABLE payrolls
  ADD COLUMN taxable_gross DECIMAL(15, 2) NOT NULL DEFAULT 0 AFTER net_salary,
  ADD COLUMN pension_contribution DECIMAL(15, 2) NOT NULL DEFAULT 0 AFTER taxable_gross,
  ADD COLUMN pph21_amount DECIMAL(15, 2) NOT NULL DEFAULT 0 AFTER pension_contribution,
  ADD COLUMN is_tax_settlement TINYINT(1) NOT NULL DEFAULT 0 AFTER pph21_amount;

-- Existing payrolls: derive the figures from their detail lines
UPDATE payrolls p
LEFT JOIN (
  SELECT
    payroll_id,
    SUM(CASE WHEN code IN ('BPJS_KESEHATAN_R', 'BPJS_JKK_R', 'BPJS_JKM_R')
              OR (code IS NULL AND type = 'ALLOWANCE' AND title LIKE 'Uang Lembur%')
        THEN amount ELSE 0 END) AS taxable_extra,
    SUM(CASE WHEN code IN ('BPJS_JHT_E', 'BPJS_JP_E') THEN amount ELSE 0 END) AS pension,
    SUM(CASE WHEN code = 'PPH21' THEN amount ELSE 0 END) AS pph21
  FROM payroll_details
  GROUP BY payroll_id
) d ON d.payroll_id = p.id
SET
  p.taxable_gross = COALESCE(p.base_salary, 0) + COALESCE(d.taxable_extra, 0),
  p.pension_contribution = COALESCE(d.pension, 0),
  p.pph21_amount = COALESCE(d.pph21, 0),
  p.updated_at = p.updated_at;

-- Income and tax of months that were paid outside this system
CREATE TABLE pph21_opening_balances (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  company_id BIGINT NOT NULL,
  employee_id BIGINT NOT NULL,
  year INT NOT NULL,
  from_month TINYINT NOT NULL,
  until_month TINYINT NOT NULL,
  taxable_gross DECIMAL(15, 2) NOT NULL,
  pension_contribution DECIMAL(15, 2) NOT NULL DEFAULT 0,
  pph21_amount DECIMAL(15, 2) NOT NULL DEFAULT 0,
  UNIQUE KEY uq_pph21_opening_balance (employee_id, year),
  INDEX idx_pph21_opening_balance_company (company_id),
  CONSTRAINT fk_pph21_opening_balance_company FOREIGN KEY (company_id) REFERENCES companies(id) ON DELETE CASCADE ON UPDATE CASCADE,
  CONSTRAINT fk_pph21_opening_balance_employee FOREIGN KEY (employee_id) REFERENCES employees(id) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
