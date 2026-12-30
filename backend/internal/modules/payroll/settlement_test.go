package payroll

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/loan"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const settlementYear = 2026

func taxRecords(employeeID uint, fromMonth, untilMonth int) []TaxRecord {
	var records []TaxRecord
	for m := fromMonth; m <= untilMonth; m++ {
		records = append(records, TaxRecord{
			EmployeeID: employeeID, PeriodDate: time.Date(settlementYear, time.Month(m), 1, 0, 0, 0, 0, time.Local),
			TaxableGross: 10000000, PensionContribution: 300000, PPh21Amount: 200000,
		})
	}
	return records
}

func settlementEmployee(id uint, name string) user.Employee {
	return user.Employee{
		ID: id, UserID: id * 10, FullName: name, NIK: fmt.Sprintf("EMP%03d", id),
		BaseSalary: 10000000, MaritalStatus: constants.MaritalStatusMarried, DependentsCount: 1,
	}
}

func lastDay(year int, month time.Month, day int) *time.Time {
	d := time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	return &d
}

type settlementFixture struct {
	svc  Service
	repo *mockRepo
	tax  *mockTaxProvider
	bpjs *mockBPJSProvider

	overtime *mockOvertimeProvider
}

func newSettlementFixture(month int, employees []user.Employee, records []TaxRecord, balances []TaxOpeningBalance) settlementFixture {
	repo, userP, attend := &mockRepo{}, &mockUserProvider{}, &mockAttendanceProvider{}
	reimburse, loanP, overtimeP := &mockReimbursementProvider{}, &mockLoanProvider{}, &mockOvertimeProvider{}
	bpjsP, taxP := &mockBPJSProvider{}, &mockTaxProvider{}

	userP.On("FindAllEmployeeActive", mock.Anything).Return(employees, nil)
	repo.On("GetExistingEmployeeID", mock.Anything, month, settlementYear).Return(map[uint]bool{}, nil)
	repo.On("FindTaxRecords", mock.Anything, settlementYear).Return(records, nil)
	repo.On("FindTaxOpeningBalances", mock.Anything, settlementYear).Return(balances, nil)
	repo.On("CreateBulk", mock.Anything, mock.Anything).Return(nil)
	attend.On("GetBulkLateDuration", mock.Anything, month, settlementYear).Return(map[uint]int{}, nil)
	reimburse.On("GetBulkApprovedAmount", mock.Anything, month, settlementYear).Return(map[uint]float64{}, nil)
	loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, mock.Anything).Return(map[uint]loan.Loan{}, nil)
	overtimeP.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, month, settlementYear, mock.Anything).Return(map[uint]int{}, nil)
	bpjsP.On("CalculateAll", mock.Anything, mock.Anything, mock.Anything).Return([]bpjs.BPJSComponent{
		{Type: "JKM", EmployerAmount: 30000, IsEmployerBorne: true},
		{Type: "JHT", EmployeeAmount: 200000},
		{Type: "JP", EmployeeAmount: 100000},
	}, nil)
	taxP.On("CalculateTER", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(&tax.PPh21Result{MonthlyPPh21: 200000}, nil)

	svc := NewService(repo, userP, reimburse, attend, nil, nil, nil, nil, nil, loanP, overtimeP, taxP, bpjsP)
	return settlementFixture{svc: svc, repo: repo, tax: taxP, bpjs: bpjsP, overtime: overtimeP}
}

func (f settlementFixture) generate(req GenerateRequest) (*GenerateResponse, error) {
	req.Year = settlementYear
	return f.svc.GenerateAll(testutil.CtxWithTenant(1, 1, false), &req)
}

func (f settlementFixture) created(t *testing.T) []Payroll {
	t.Helper()
	for _, c := range f.repo.Calls {
		if c.Method == "CreateBulk" {
			return *c.Arguments.Get(1).(*[]Payroll)
		}
	}
	return nil
}

func detailByCode(p Payroll, code string) *PayrollDetail {
	for _, d := range p.Details {
		if d.Code != nil && *d.Code == code {
			return &d
		}
	}
	return nil
}

func TestGenerateAll_StoresTaxFiguresOfTheMonth(t *testing.T) {
	f := newSettlementFixture(6, []user.Employee{settlementEmployee(1, "Siti")}, nil, nil)

	_, err := f.generate(GenerateRequest{Month: 6})

	require.NoError(t, err)
	created := f.created(t)
	require.Len(t, created, 1)
	assert.Equal(t, float64(10030000), created[0].TaxableGross)
	assert.Equal(t, float64(300000), created[0].PensionContribution)
	assert.Equal(t, float64(200000), created[0].PPh21Amount)
	assert.False(t, created[0].IsTaxSettlement)
	f.tax.AssertNotCalled(t, "CalculateAnnual", mock.Anything, mock.Anything)
}

func TestGenerateAll_DecemberSettlesTheYear(t *testing.T) {
	records := append(taxRecords(1, 1, 11), taxRecords(2, 1, 11)...)
	f := newSettlementFixture(12, []user.Employee{settlementEmployee(1, "Siti")}, records, nil)
	f.tax.On("CalculateAnnual", mock.Anything, tax.AnnualTaxInput{
		Year: settlementYear, PTKPCode: "K/1", Months: 12,
		Gross: 11*10000000 + 10030000, PensionContribution: 12 * 300000, TaxPaid: 11 * 200000,
	}).Return(&tax.AnnualSettlement{TaxDue: 750000}, nil)

	_, err := f.generate(GenerateRequest{Month: 12})

	require.NoError(t, err)
	created := f.created(t)
	require.Len(t, created, 1)
	p := created[0]
	assert.True(t, p.IsTaxSettlement)
	assert.Equal(t, float64(750000), p.PPh21Amount)
	assert.Equal(t, float64(10000000-300000-750000), p.NetSalary)
	line := detailByCode(p, "PPH21")
	require.NotNil(t, line)
	assert.Equal(t, constants.DetailTypeDeduction, line.Type)
	assert.Equal(t, float64(750000), line.Amount)
	f.tax.AssertNotCalled(t, "CalculateTER", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestGenerateAll_DecemberRefundsOverpaidTax(t *testing.T) {
	f := newSettlementFixture(12, []user.Employee{settlementEmployee(1, "Siti")}, taxRecords(1, 1, 11), nil)
	f.tax.On("CalculateAnnual", mock.Anything, mock.Anything).Return(&tax.AnnualSettlement{TaxDue: -500000}, nil)

	_, err := f.generate(GenerateRequest{Month: 12})

	require.NoError(t, err)
	p := f.created(t)[0]
	assert.Equal(t, float64(-500000), p.PPh21Amount)
	assert.Equal(t, float64(10500000), p.TotalAllowance)
	assert.Equal(t, float64(300000), p.TotalDeduction)
	assert.Equal(t, float64(10200000), p.NetSalary)
	assert.Nil(t, detailByCode(p, "PPH21"))
	refund := detailByCode(p, "PPH21_REFUND")
	require.NotNil(t, refund)
	assert.Equal(t, constants.DetailTypeAllowance, refund.Type)
	assert.Equal(t, float64(500000), refund.Amount)
}

func TestGenerateAll_OpeningBalanceCountsTowardTheYear(t *testing.T) {
	balances := []TaxOpeningBalance{{
		EmployeeID: 1, Year: settlementYear, FromMonth: 1, UntilMonth: 6,
		TaxableGross: 54000000, PensionContribution: 1500000, PPh21Amount: 900000,
	}}
	f := newSettlementFixture(12, []user.Employee{settlementEmployee(1, "Siti")}, taxRecords(1, 7, 11), balances)
	f.tax.On("CalculateAnnual", mock.Anything, tax.AnnualTaxInput{
		Year: settlementYear, PTKPCode: "K/1", Months: 12,
		Gross: 54000000 + 5*10000000 + 10030000, PensionContribution: 1500000 + 6*300000, TaxPaid: 900000 + 5*200000,
	}).Return(&tax.AnnualSettlement{}, nil)

	_, err := f.generate(GenerateRequest{Month: 12})

	require.NoError(t, err)
	require.Len(t, f.created(t), 1)
	f.tax.AssertNumberOfCalls(t, "CalculateAnnual", 1)
}

func TestGenerateAll_LeaverIsSettledInLastMonth(t *testing.T) {
	leaver, stayer := settlementEmployee(1, "Siti"), settlementEmployee(2, "Budi")
	leaver.LastWorkingDate = lastDay(settlementYear, time.August, 15)
	records := append(taxRecords(1, 1, 7), taxRecords(2, 1, 7)...)
	f := newSettlementFixture(8, []user.Employee{leaver, stayer}, records, nil)
	f.tax.On("CalculateAnnual", mock.Anything, mock.MatchedBy(func(in tax.AnnualTaxInput) bool { return in.Months == 8 })).
		Return(&tax.AnnualSettlement{TaxDue: -100000}, nil).Once()

	resp, err := f.generate(GenerateRequest{Month: 8})

	require.NoError(t, err)
	assert.Empty(t, resp.Warnings)
	created := f.created(t)
	require.Len(t, created, 2)
	assert.True(t, created[0].IsTaxSettlement)
	assert.False(t, created[1].IsTaxSettlement)
	f.tax.AssertNumberOfCalls(t, "CalculateAnnual", 1)
}

func TestGenerateAll_SkipsEmployeesWhoLeftEarlier(t *testing.T) {
	leaver, stayer := settlementEmployee(1, "Siti"), settlementEmployee(2, "Budi")
	leaver.LastWorkingDate = lastDay(settlementYear, time.August, 31)
	settled := taxRecords(1, 1, 8)
	settled[7].IsTaxSettlement = true

	t.Run("settled", func(t *testing.T) {
		f := newSettlementFixture(9, []user.Employee{leaver, stayer}, settled, nil)

		resp, err := f.generate(GenerateRequest{Month: 9})

		require.NoError(t, err)
		assert.Empty(t, resp.Warnings)
		require.Len(t, f.created(t), 1)
		assert.Equal(t, uint(2), f.created(t)[0].EmployeeID)
	})

	t.Run("warns when the tax was never settled", func(t *testing.T) {
		f := newSettlementFixture(9, []user.Employee{leaver}, taxRecords(1, 1, 8), nil)

		resp, err := f.generate(GenerateRequest{Month: 9})

		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Zero(t, resp.SuccessCount)
		require.Len(t, resp.Warnings, 1)
		assert.Contains(t, resp.Warnings[0], "Siti")
		assert.Contains(t, resp.Warnings[0], "Agustus 2026")
		f.repo.AssertNotCalled(t, "CreateBulk", mock.Anything, mock.Anything)
	})
}

func TestGenerateAll_IncompleteYearNeedsConfirmation(t *testing.T) {
	employees := []user.Employee{settlementEmployee(1, "Siti"), settlementEmployee(2, "Budi")}
	records := append(taxRecords(1, 1, 11), taxRecords(2, 9, 10)...)

	t.Run("stops and lists the missing months", func(t *testing.T) {
		f := newSettlementFixture(12, employees, records, nil)
		f.tax.On("CalculateAnnual", mock.Anything, mock.Anything).Return(&tax.AnnualSettlement{}, nil)

		_, err := f.generate(GenerateRequest{Month: 12})

		var incomplete *IncompleteTaxYearError
		require.ErrorAs(t, err, &incomplete)
		assert.Equal(t, []IncompleteTaxYear{{
			EmployeeID: 2, EmployeeName: "Budi", EmployeeNIK: "EMP002", MissingMonths: []int{1, 2, 3, 4, 5, 6, 7, 8, 11},
		}}, incomplete.Employees)
		f.repo.AssertNotCalled(t, "CreateBulk", mock.Anything, mock.Anything)
	})

	t.Run("settles the months worked once confirmed", func(t *testing.T) {
		f := newSettlementFixture(12, employees, records, nil)
		f.tax.On("CalculateAnnual", mock.Anything, mock.MatchedBy(func(in tax.AnnualTaxInput) bool { return in.Months == 12 || in.Months == 3 })).
			Return(&tax.AnnualSettlement{}, nil)

		_, err := f.generate(GenerateRequest{Month: 12, AllowIncompleteYear: true})

		require.NoError(t, err)
		assert.Len(t, f.created(t), 2)
		f.tax.AssertNumberOfCalls(t, "CalculateAnnual", 2)
	})

	t.Run("does not matter before the settlement", func(t *testing.T) {
		f := newSettlementFixture(11, employees, nil, nil)

		_, err := f.generate(GenerateRequest{Month: 11})

		require.NoError(t, err)
	})
}

func TestGenerateAll_DoesNotAddMonthsBeforeASettlement(t *testing.T) {
	settled := taxRecords(1, 12, 12)
	settled[0].IsTaxSettlement = true
	f := newSettlementFixture(11, []user.Employee{settlementEmployee(1, "Siti"), settlementEmployee(2, "Budi")}, settled, nil)

	resp, err := f.generate(GenerateRequest{Month: 11})

	require.NoError(t, err)
	require.Len(t, f.created(t), 1)
	assert.Equal(t, uint(2), f.created(t)[0].EmployeeID)
	require.Len(t, resp.Warnings, 1)
	assert.Contains(t, resp.Warnings[0], "Siti")
}

func TestGenerateAll_RejectsMonthCoveredByOpeningBalance(t *testing.T) {
	balances := []TaxOpeningBalance{{EmployeeID: 1, Year: settlementYear, FromMonth: 1, UntilMonth: 6}}
	f := newSettlementFixture(6, []user.Employee{settlementEmployee(1, "Siti")}, nil, balances)

	_, err := f.generate(GenerateRequest{Month: 6})

	require.ErrorIs(t, err, ErrInvalidTaxData)
	assert.ErrorContains(t, err, "Siti")
	f.repo.AssertNotCalled(t, "CreateBulk", mock.Anything, mock.Anything)
}

func TestSaveTaxOpeningBalance(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)
	amount := func(v float64) *float64 { return &v }
	req := &TaxOpeningBalanceRequest{
		EmployeeID: 1, Year: settlementYear, FromMonth: 1, UntilMonth: 6,
		TaxableGross: 60000000, PensionContribution: amount(1800000), PPh21Amount: amount(0),
	}
	employees := []user.Employee{settlementEmployee(1, "Siti")}

	t.Run("saves", func(t *testing.T) {
		f := newSettlementFixture(12, employees, taxRecords(1, 7, 8), nil)
		f.repo.On("SaveTaxOpeningBalance", mock.Anything, &TaxOpeningBalance{
			CompanyID: 1, EmployeeID: 1, Year: settlementYear, FromMonth: 1, UntilMonth: 6,
			TaxableGross: 60000000, PensionContribution: 1800000, PPh21Amount: 0,
		}).Return(nil)

		require.NoError(t, f.svc.SaveTaxOpeningBalance(ctx, req))
		f.repo.AssertCalled(t, "SaveTaxOpeningBalance", mock.Anything, mock.Anything)
	})

	settled := taxRecords(1, 7, 8)
	settled[1].IsTaxSettlement = true
	rejected := map[string]struct {
		employees []user.Employee
		records   []TaxRecord
		message   string
	}{
		"employee of another company": {nil, nil, "Karyawan tidak ditemukan"},
		"month already has a payroll": {employees, taxRecords(1, 6, 8), "Juni 2026"},
		"tax year has been settled":   {employees, settled, "sudah dihitung final"},
	}
	for name, tt := range rejected {
		t.Run(name, func(t *testing.T) {
			f := newSettlementFixture(12, tt.employees, tt.records, nil)

			err := f.svc.SaveTaxOpeningBalance(ctx, req)

			require.ErrorIs(t, err, ErrInvalidTaxData)
			assert.ErrorContains(t, err, tt.message)
			f.repo.AssertNotCalled(t, "SaveTaxOpeningBalance", mock.Anything, mock.Anything)
		})
	}
}

func TestDeleteTaxOpeningBalance(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	f := newSettlementFixture(12, nil, taxRecords(1, 7, 8), nil)
	f.repo.On("DeleteTaxOpeningBalance", mock.Anything, uint(1), settlementYear).Return(nil)
	require.NoError(t, f.svc.DeleteTaxOpeningBalance(ctx, 1, settlementYear))
	f.repo.AssertCalled(t, "DeleteTaxOpeningBalance", mock.Anything, uint(1), settlementYear)

	settled := taxRecords(1, 7, 8)
	settled[1].IsTaxSettlement = true
	f = newSettlementFixture(12, nil, settled, nil)
	require.ErrorIs(t, f.svc.DeleteTaxOpeningBalance(ctx, 1, settlementYear), ErrInvalidTaxData)
	f.repo.AssertNotCalled(t, "DeleteTaxOpeningBalance", mock.Anything, mock.Anything, mock.Anything)
}

func TestListTaxOpeningBalances(t *testing.T) {
	balance := TaxOpeningBalance{EmployeeID: 2, Year: settlementYear, FromMonth: 1, UntilMonth: 3}
	f := newSettlementFixture(12, []user.Employee{settlementEmployee(1, "Siti"), settlementEmployee(2, "Budi")}, nil, []TaxOpeningBalance{balance})

	got, err := f.svc.ListTaxOpeningBalances(testutil.CtxWithTenant(1, 1, false), settlementYear)

	require.NoError(t, err)
	assert.Equal(t, []TaxOpeningBalanceResponse{
		{EmployeeID: 1, EmployeeName: "Siti", EmployeeNIK: "EMP001"},
		{EmployeeID: 2, EmployeeName: "Budi", EmployeeNIK: "EMP002", Balance: &balance},
	}, got)
}

func TestSaveTaxOpeningBalance_RepoError(t *testing.T) {
	f := newSettlementFixture(12, []user.Employee{settlementEmployee(1, "Siti")}, nil, nil)
	f.repo.On("SaveTaxOpeningBalance", mock.Anything, mock.Anything).Return(errors.New("db error"))
	zero := 0.0

	err := f.svc.SaveTaxOpeningBalance(testutil.CtxWithTenant(1, 1, false), &TaxOpeningBalanceRequest{
		EmployeeID: 1, Year: settlementYear, FromMonth: 1, UntilMonth: 1, TaxableGross: 1, PensionContribution: &zero, PPh21Amount: &zero,
	})

	assert.ErrorContains(t, err, "db error")
	assert.NotErrorIs(t, err, ErrInvalidTaxData)
}
