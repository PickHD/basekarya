package payroll

import (
	"context"
	"fmt"
	"slices"

	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/utils"
)

func (s *service) ListTaxOpeningBalances(ctx context.Context, year int) ([]TaxOpeningBalanceResponse, error) {
	employees, err := s.user.FindAllEmployeeActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch employees: %w", err)
	}
	balances, err := s.repo.FindTaxOpeningBalances(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch PPh 21 opening balances: %w", err)
	}

	byEmployee := make(map[uint]*TaxOpeningBalance, len(balances))
	for i, b := range balances {
		byEmployee[b.EmployeeID] = &balances[i]
	}
	list := make([]TaxOpeningBalanceResponse, 0, len(employees))
	for _, emp := range employees {
		list = append(list, TaxOpeningBalanceResponse{
			EmployeeID: emp.ID, EmployeeName: emp.FullName, EmployeeNIK: emp.NIK, Balance: byEmployee[emp.ID],
		})
	}
	return list, nil
}

func (s *service) SaveTaxOpeningBalance(ctx context.Context, req *TaxOpeningBalanceRequest) error {
	employees, err := s.user.FindAllEmployeeActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch employees: %w", err)
	}
	if !slices.ContainsFunc(employees, func(e user.Employee) bool { return e.ID == req.EmployeeID }) {
		return fmt.Errorf("%w: employee not found", ErrInvalidTaxData)
	}

	year, err := s.findOpenTaxYear(ctx, req.EmployeeID, req.Year)
	if err != nil {
		return err
	}
	for month := req.FromMonth; month <= req.UntilMonth; month++ {
		if year.hasPayroll(month) {
			return fmt.Errorf("%w: %s already has a payroll", ErrInvalidTaxData, monthName(req.Year, month))
		}
	}

	return s.repo.SaveTaxOpeningBalance(ctx, &TaxOpeningBalance{
		CompanyID:           utils.GetCompanyIDFromCtx(ctx),
		EmployeeID:          req.EmployeeID,
		Year:                req.Year,
		FromMonth:           req.FromMonth,
		UntilMonth:          req.UntilMonth,
		TaxableGross:        req.TaxableGross,
		PensionContribution: *req.PensionContribution,
		PPh21Amount:         *req.PPh21Amount,
	})
}

func (s *service) DeleteTaxOpeningBalance(ctx context.Context, employeeID uint, year int) error {
	if _, err := s.findOpenTaxYear(ctx, employeeID, year); err != nil {
		return err
	}
	return s.repo.DeleteTaxOpeningBalance(ctx, employeeID, year)
}

// findOpenTaxYear rejects a settled year, because its tax was calculated from the opening
// balance as it was at that time.
func (s *service) findOpenTaxYear(ctx context.Context, employeeID uint, year int) (taxYear, error) {
	years, err := s.findTaxYears(ctx, year)
	if err != nil {
		return taxYear{}, err
	}
	if years[employeeID].settledFrom(1) {
		return taxYear{}, fmt.Errorf("%w: PPh 21 of %d is already settled for this employee", ErrInvalidTaxData, year)
	}
	return years[employeeID], nil
}
