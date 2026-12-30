package payroll

import (
	"testing"
	"time"

	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/modules/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWorkedDays(t *testing.T) {
	november := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.Local)
	february := time.Date(2028, time.February, 1, 0, 0, 0, 0, time.Local)
	tests := []struct {
		name       string
		join, last *time.Time
		period     time.Time
		worked     int
		total      int
	}{
		{"no dates", nil, nil, november, 30, 30},
		{"joined on the first", lastDay(2026, time.November, 1), nil, november, 30, 30},
		{"joined on the 16th", lastDay(2026, time.November, 16), nil, november, 15, 30},
		{"joined on the last day", lastDay(2026, time.November, 30), nil, november, 1, 30},
		{"joined earlier", lastDay(2025, time.December, 20), nil, november, 30, 30},
		{"joins next month", lastDay(2026, time.December, 1), nil, november, 0, 30},
		{"left on the 15th", nil, lastDay(2026, time.November, 15), november, 15, 30},
		{"left on the last day", nil, lastDay(2026, time.November, 30), november, 30, 30},
		{"leaves later", nil, lastDay(2027, time.January, 5), november, 30, 30},
		{"left earlier", nil, lastDay(2026, time.October, 31), november, 0, 30},
		{"joined and left", lastDay(2026, time.November, 10), lastDay(2026, time.November, 12), november, 3, 30},
		{"leap year", lastDay(2028, time.February, 29), nil, february, 1, 29},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			worked, total := workedDays(user.Employee{JoinDate: tt.join, LastWorkingDate: tt.last}, tt.period)

			assert.Equal(t, []int{tt.worked, tt.total}, []int{worked, total})
		})
	}
}

func TestGenerateAll_ProratesTheFirstMonth(t *testing.T) {
	joiner := settlementEmployee(1, "Siti")
	joiner.JoinDate = lastDay(settlementYear, time.November, 16)
	f := newSettlementFixture(11, []user.Employee{joiner}, nil, nil)

	resp, err := f.generate(GenerateRequest{Month: 11})

	require.NoError(t, err)
	assert.Empty(t, resp.Warnings)
	require.Len(t, f.created(t), 1)
	p := f.created(t)[0]
	assert.Equal(t, float64(5000000), p.BaseSalary)
	assert.Equal(t, "Base Salary (15/30 hari)", p.Details[0].Title)
	assert.Equal(t, float64(5000000), p.Details[0].Amount)
	assert.Equal(t, float64(5000000), p.TotalAllowance)
	assert.Equal(t, float64(5000000-300000-200000), p.NetSalary)
	assert.Equal(t, float64(5030000), p.TaxableGross)
	f.bpjs.AssertCalled(t, "CalculateAll", mock.Anything, float64(10000000), mock.Anything)
}

func TestGenerateAll_FullMonthKeepsTheSalary(t *testing.T) {
	f := newSettlementFixture(11, []user.Employee{settlementEmployee(1, "Siti")}, nil, nil)

	_, err := f.generate(GenerateRequest{Month: 11})

	require.NoError(t, err)
	assert.Equal(t, "Base Salary", f.created(t)[0].Details[0].Title)
	assert.Equal(t, float64(10000000), f.created(t)[0].BaseSalary)
}

func TestGenerateAll_ProratesTheLastMonth(t *testing.T) {
	leaver := settlementEmployee(1, "Siti")
	leaver.BaseSalary = 10000001
	leaver.LastWorkingDate = lastDay(settlementYear, time.August, 10)
	f := newSettlementFixture(8, []user.Employee{leaver}, taxRecords(1, 1, 7), nil)
	f.tax.On("CalculateAnnual", mock.Anything, mock.MatchedBy(func(in tax.AnnualTaxInput) bool {
		return in.Gross == 7*10000000+3225807+30000 && in.Months == 8
	})).Return(&tax.AnnualSettlement{}, nil)

	_, err := f.generate(GenerateRequest{Month: 8})

	require.NoError(t, err)
	assert.Equal(t, float64(3225807), f.created(t)[0].BaseSalary, "rounded to whole rupiah")
	assert.Equal(t, "Base Salary (10/31 hari)", f.created(t)[0].Details[0].Title)
}

func TestGenerateAll_OvertimeUsesTheFullSalary(t *testing.T) {
	joiner := settlementEmployee(1, "Siti")
	joiner.BaseSalary = 1730000
	joiner.JoinDate = lastDay(settlementYear, time.November, 16)
	f := newSettlementFixture(11, []user.Employee{joiner}, nil, nil)
	f.overtime.ExpectedCalls = nil
	f.overtime.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, 11, settlementYear, mock.Anything).Return(map[uint]int{1: 60}, nil)

	_, err := f.generate(GenerateRequest{Month: 11})

	require.NoError(t, err)
	assert.Equal(t, float64(865000+15000), f.created(t)[0].TotalAllowance)
}

func TestGenerateAll_SkipsEmployeesWhoJoinLater(t *testing.T) {
	joiner := settlementEmployee(1, "Siti")
	joiner.JoinDate = lastDay(settlementYear, time.December, 1)
	f := newSettlementFixture(11, []user.Employee{joiner, settlementEmployee(2, "Budi")}, nil, nil)

	resp, err := f.generate(GenerateRequest{Month: 11})

	require.NoError(t, err)
	assert.Empty(t, resp.Warnings)
	require.Len(t, f.created(t), 1)
	assert.Equal(t, uint(2), f.created(t)[0].EmployeeID)
}

func TestGenerateAll_MonthsBeforeJoiningAreNotMissing(t *testing.T) {
	joiner := settlementEmployee(1, "Siti")
	joiner.JoinDate = lastDay(settlementYear, time.September, 10)

	t.Run("settles from the join month", func(t *testing.T) {
		f := newSettlementFixture(12, []user.Employee{joiner}, taxRecords(1, 9, 11), nil)
		f.tax.On("CalculateAnnual", mock.Anything, mock.MatchedBy(func(in tax.AnnualTaxInput) bool { return in.Months == 4 })).
			Return(&tax.AnnualSettlement{}, nil)

		_, err := f.generate(GenerateRequest{Month: 12})

		require.NoError(t, err)
		assert.Len(t, f.created(t), 1)
	})

	t.Run("still reports gaps after it", func(t *testing.T) {
		f := newSettlementFixture(12, []user.Employee{joiner}, taxRecords(1, 11, 11), nil)

		_, err := f.generate(GenerateRequest{Month: 12})

		var incomplete *IncompleteTaxYearError
		require.ErrorAs(t, err, &incomplete)
		assert.Equal(t, []int{9, 10}, incomplete.Employees[0].MissingMonths)
	})

	t.Run("joined in an earlier year", func(t *testing.T) {
		old := joiner
		old.JoinDate = lastDay(settlementYear-1, time.September, 10)
		f := newSettlementFixture(12, []user.Employee{old}, taxRecords(1, 2, 11), nil)

		_, err := f.generate(GenerateRequest{Month: 12})

		var incomplete *IncompleteTaxYearError
		require.ErrorAs(t, err, &incomplete)
		assert.Equal(t, []int{1}, incomplete.Employees[0].MissingMonths)
	})
}

// BPJS is charged for the whole month, so it can exceed the pay of a few days.
func TestGenerateAll_WarnsAboutNegativeNetSalary(t *testing.T) {
	joiner := settlementEmployee(1, "Siti")
	joiner.JoinDate = lastDay(settlementYear, time.November, 30)
	f := newSettlementFixture(11, []user.Employee{joiner}, nil, nil)

	resp, err := f.generate(GenerateRequest{Month: 11})

	require.NoError(t, err)
	assert.Negative(t, f.created(t)[0].NetSalary)
	require.Len(t, resp.Warnings, 1)
	assert.Contains(t, resp.Warnings[0], "Siti")
	assert.Contains(t, resp.Warnings[0], "negative")
}
