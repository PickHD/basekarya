DROP TABLE IF EXISTS pph21_opening_balances;
ALTER TABLE payrolls
  DROP COLUMN is_tax_settlement,
  DROP COLUMN pph21_amount,
  DROP COLUMN pension_contribution,
  DROP COLUMN taxable_gross;
ALTER TABLE employees DROP COLUMN last_working_date;
