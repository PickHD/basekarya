-- Payroll prorates the salary of the month in which the employee starts
ALTER TABLE employees
  ADD COLUMN join_date DATE NULL AFTER position;
