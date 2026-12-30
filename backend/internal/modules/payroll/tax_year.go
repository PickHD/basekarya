package payroll

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/apperror"
)

// ErrInvalidTaxData means the stored or submitted PPh 21 data must be corrected first.
var ErrInvalidTaxData = apperror.Unprocessable("Data PPh 21 tidak valid")

// IncompleteTaxYearError lists employees whose PPh 21 cannot be settled reliably, because
// months of the year have neither a payroll nor an opening balance.
type IncompleteTaxYearError struct {
	Employees []IncompleteTaxYear
}

func (e *IncompleteTaxYearError) Error() string {
	names := make([]string, len(e.Employees))
	for i, emp := range e.Employees {
		names[i] = emp.EmployeeName
	}
	return "Ada bulan tanpa payroll atau saldo awal PPh 21 untuk: " + strings.Join(names, ", ")
}

// taxYear is what is known about an employee's income and PPh 21 in one year.
type taxYear struct {
	payrolls       []TaxRecord
	openingBalance *TaxOpeningBalance
}

func (y taxYear) coveredByOpeningBalance(month int) bool {
	return y.openingBalance != nil && month >= y.openingBalance.FromMonth && month <= y.openingBalance.UntilMonth
}

func (y taxYear) hasPayroll(month int) bool {
	return slices.ContainsFunc(y.payrolls, func(r TaxRecord) bool { return int(r.PeriodDate.Month()) == month })
}

// missingMonths returns the months without any data, from the first one until before the last one.
func (y taxYear) missingMonths(from, before int) []int {
	var missing []int
	for month := from; month < before; month++ {
		if !y.hasPayroll(month) && !y.coveredByOpeningBalance(month) {
			missing = append(missing, month)
		}
	}
	return missing
}

func (y taxYear) settledFrom(month int) bool {
	return slices.ContainsFunc(y.payrolls, func(r TaxRecord) bool {
		return r.IsTaxSettlement && int(r.PeriodDate.Month()) >= month
	})
}

type taxTotals struct {
	months              int
	gross               float64
	pensionContribution float64
	taxPaid             float64
}

func (y taxYear) totals() taxTotals {
	var t taxTotals
	for _, r := range y.payrolls {
		t.months++
		t.gross += r.TaxableGross
		t.pensionContribution += r.PensionContribution
		t.taxPaid += r.PPh21Amount
	}
	if b := y.openingBalance; b != nil {
		t.months += b.UntilMonth - b.FromMonth + 1
		t.gross += b.TaxableGross
		t.pensionContribution += b.PensionContribution
		t.taxPaid += b.PPh21Amount
	}
	return t
}

func (s *service) findTaxYears(ctx context.Context, year int) (map[uint]taxYear, error) {
	records, err := s.repo.FindTaxRecords(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch PPh 21 of %d: %w", year, err)
	}
	balances, err := s.repo.FindTaxOpeningBalances(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch PPh 21 opening balances of %d: %w", year, err)
	}

	years := make(map[uint]taxYear)
	for _, r := range records {
		y := years[r.EmployeeID]
		y.payrolls = append(y.payrolls, r)
		years[r.EmployeeID] = y
	}
	for i, b := range balances {
		y := years[b.EmployeeID]
		y.openingBalance = &balances[i]
		years[b.EmployeeID] = y
	}
	return years, nil
}

// employmentEnd compares an employee's last working month with the payroll period.
func employmentEnd(emp user.Employee, period time.Time) (alreadyLeft, leavesThisMonth bool) {
	if emp.LastWorkingDate == nil {
		return false, false
	}
	last := time.Date(emp.LastWorkingDate.Year(), emp.LastWorkingDate.Month(), 1, 0, 0, 0, 0, period.Location())
	return last.Before(period), last.Equal(period)
}

var monthNames = [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli",
	"Agustus", "September", "Oktober", "November", "Desember"}

func monthName(year, month int) string {
	return fmt.Sprintf("%s %d", monthNames[month-1], year)
}
