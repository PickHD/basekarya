package seeder

import (
	"testing"
	"time"

	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func globalBracketCount(t *testing.T, db *testutil.TestDB, category string) int64 {
	t.Helper()
	var count int64
	require.NoError(t, db.DB.Model(&tax.TERBracket{}).
		Where("category = ? AND company_id IS NULL", category).
		Count(&count).Error)
	return count
}

func TestSeedTERBrackets_SeedsEveryCategory(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	require.NoError(t, seedTERBrackets(db.DB))

	assert.EqualValues(t, 44, globalBracketCount(t, db, "A"))
	assert.EqualValues(t, 40, globalBracketCount(t, db, "B"))
	assert.EqualValues(t, 41, globalBracketCount(t, db, "C"))
}

func TestSeedTERBrackets_BracketsRiseWithinCategory(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	require.NoError(t, seedTERBrackets(db.DB))

	for _, category := range []string{"A", "B", "C"} {
		var brackets []tax.TERBracket
		require.NoError(t, db.DB.Where("category = ?", category).Order("bracket_number").Find(&brackets).Error)
		require.NotEmpty(t, brackets, "category %s", category)

		assert.Zero(t, brackets[0].MinMonthlySalary, "category %s", category)
		assert.Zero(t, brackets[0].Rate, "category %s", category)
		for i, b := range brackets {
			assert.Equal(t, i+1, b.BracketNumber, "category %s", category)
			if i > 0 {
				assert.Greater(t, b.MinMonthlySalary, brackets[i-1].MinMonthlySalary, "category %s bracket %d", category, b.BracketNumber)
				assert.Greater(t, b.Rate, brackets[i-1].Rate, "category %s bracket %d", category, b.BracketNumber)
			}
		}
	}
}

// The expected amounts come from the monthly tables in the annex of PP 58/2023.
func TestSeedTERBrackets_TaxMatchesRegulation(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	require.NoError(t, seedTERBrackets(db.DB))
	svc := tax.NewService(tax.NewRepository(db.DB))
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		status     constants.MaritalStatus
		dependents int
		gross      float64
		wantTax    float64
	}{
		{"A mid", constants.MaritalStatusSingle, 0, 10_000_000, 200_000},
		{"A top", constants.MaritalStatusSingle, 0, 1_500_000_000, 510_000_000},
		{"B upper limit of 0%", constants.MaritalStatusMarried, 1, 6_200_000, 0},
		{"B first taxed bracket", constants.MaritalStatusMarried, 1, 6_400_000, 16_000},
		{"B mid", constants.MaritalStatusMarried, 2, 10_000_000, 150_000},
		{"B 9%", constants.MaritalStatusSingle, 2, 25_000_000, 2_250_000},
		{"B 25%", constants.MaritalStatusSingle, 3, 120_000_000, 30_000_000},
		{"B top", constants.MaritalStatusMarried, 1, 1_500_000_000, 510_000_000},
		{"C upper limit of 0%", constants.MaritalStatusMarried, 3, 6_600_000, 0},
		{"C first taxed bracket", constants.MaritalStatusMarried, 3, 6_800_000, 17_000},
		{"C 1.75%", constants.MaritalStatusMarried, 3, 11_000_000, 192_500},
		{"C 9%", constants.MaritalStatusMarried, 3, 25_000_000, 2_250_000},
		{"C 25%", constants.MaritalStatusMarried, 4, 120_000_000, 30_000_000},
		{"C top", constants.MaritalStatusMarried, 3, 1_500_000_000, 510_000_000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.CalculateTER(ctx, tt.gross, tt.status, tt.dependents, time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC))
			require.NoError(t, err)
			assert.Equal(t, tt.wantTax, result.MonthlyPPh21)
		})
	}
}

func TestSeedTERBrackets_RerunAddsNothing(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	require.NoError(t, seedTERBrackets(db.DB))
	require.NoError(t, seedTERBrackets(db.DB))

	var count int64
	require.NoError(t, db.DB.Model(&tax.TERBracket{}).Count(&count).Error)
	assert.EqualValues(t, 125, count)
}

func TestSeedTERBrackets_CompanyOverrideDoesNotReplaceGlobalBracket(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	companyID := uint(7)
	require.NoError(t, db.DB.Create(&tax.TERBracket{
		CompanyID: &companyID, Category: "A", BracketNumber: 5,
		MinMonthlySalary: 6300000, Rate: 0.02,
		EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}).Error)

	require.NoError(t, seedTERBrackets(db.DB))

	assert.EqualValues(t, 44, globalBracketCount(t, db, "A"))
}

// PP 58/2023 applies from 1 January 2024, the earliest payroll period the API accepts.
func TestSeedTERBrackets_CoverPayrollPeriodsFrom2024(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	require.NoError(t, seedTERBrackets(db.DB))
	svc := tax.NewService(tax.NewRepository(db.DB))
	ctx := testutil.CtxWithTenant(1, 1, false)

	result, err := svc.CalculateTER(ctx, 10_000_000, constants.MaritalStatusMarried, 3, time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	assert.Equal(t, float64(150_000), result.MonthlyPPh21)
}

func TestSeedTERBrackets_BackdatesRowsFromEarlierSeed(t *testing.T) {
	db := testutil.NewTestDB(&tax.TERBracket{})
	oldDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	seeded := &tax.TERBracket{Category: "A", BracketNumber: 2, MinMonthlySalary: 5400000, Rate: 0.0025, EffectiveFrom: oldDate}
	edited := &tax.TERBracket{Category: "A", BracketNumber: 3, MinMonthlySalary: 5650000, Rate: 0.0060, EffectiveFrom: oldDate}
	require.NoError(t, db.DB.Create(seeded).Error)
	require.NoError(t, db.DB.Create(edited).Error)

	require.NoError(t, seedTERBrackets(db.DB))

	var got tax.TERBracket
	require.NoError(t, db.DB.First(&got, seeded.ID).Error)
	assert.Equal(t, "2024-01-01", got.EffectiveFrom.Format(time.DateOnly))

	got = tax.TERBracket{}
	require.NoError(t, db.DB.First(&got, edited.ID).Error)
	assert.Equal(t, "2026-01-01", got.EffectiveFrom.Format(time.DateOnly), "a rate changed by an admin is left alone")
	assert.Equal(t, 0.0060, got.Rate)
}

func employeeContributions(t *testing.T, db *testutil.TestDB, salary float64, day time.Time) map[string]float64 {
	t.Helper()
	svc := bpjs.NewService(bpjs.NewRepository(db.DB))
	components, err := svc.CalculateAll(testutil.CtxWithTenant(1, 1, false), salary, day)
	require.NoError(t, err)
	amounts := map[string]float64{}
	for _, c := range components {
		if !c.IsEmployerBorne {
			amounts[c.Type] = c.EmployeeAmount
		}
	}
	return amounts
}

// The JP wage cap changes every March, as announced by BPJS Ketenagakerjaan.
func TestSeedBPJSRateConfigs_JPUsesCapOfPeriod(t *testing.T) {
	db := testutil.NewTestDB(&bpjs.BPJSRateConfig{})
	require.NoError(t, seedBPJSRateConfigs(db.DB))

	tests := []struct {
		year   int
		month  time.Month
		wantJP float64
	}{
		{2024, time.January, 95_596},
		{2024, time.February, 95_596},
		{2024, time.March, 100_423},
		{2025, time.February, 100_423},
		{2025, time.March, 105_474},
		{2026, time.February, 105_474},
		{2026, time.March, 110_863},
		{2026, time.December, 110_863},
	}
	for _, tt := range tests {
		lastDay := time.Date(tt.year, tt.month+1, 0, 0, 0, 0, 0, time.UTC)
		got := employeeContributions(t, db, 20_000_000, lastDay)
		assert.Equal(t, map[string]float64{"KESEHATAN": 120_000, "JHT": 400_000, "JP": tt.wantJP}, got, lastDay.Format(time.DateOnly))
	}
	assert.Equal(t, float64(50_000), employeeContributions(t, db, 5_000_000, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC))["JP"])
}

func TestSeedBPJSRateConfigs_RerunAddsNothing(t *testing.T) {
	db := testutil.NewTestDB(&bpjs.BPJSRateConfig{})
	require.NoError(t, seedBPJSRateConfigs(db.DB))
	require.NoError(t, seedBPJSRateConfigs(db.DB))

	var count int64
	require.NoError(t, db.DB.Model(&bpjs.BPJSRateConfig{}).Count(&count).Error)
	assert.EqualValues(t, 8, count)
}

func TestSeedBPJSRateConfigs_UpgradesRowsFromEarlierSeed(t *testing.T) {
	db := testutil.NewTestDB(&bpjs.BPJSRateConfig{})
	oldDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	healthCap := 12000000.0
	for _, c := range []bpjs.BPJSRateConfig{
		{Type: "KESEHATAN", EmployeeRate: 0.01, EmployerRate: 0.04, MaxSalaryCap: &healthCap, IsActive: true, EffectiveFrom: oldDate},
		{Type: "JHT", EmployeeRate: 0.02, EmployerRate: 0.037, IsActive: true, EffectiveFrom: oldDate},
		{Type: "JKK", EmployerRate: 0.0054, IsActive: true, EffectiveFrom: oldDate},
		{Type: "JKM", EmployerRate: 0.003, IsActive: true, EffectiveFrom: oldDate},
		{Type: "JP", EmployeeRate: 0.01, EmployerRate: 0.02, IsActive: true, EffectiveFrom: oldDate},
	} {
		require.NoError(t, db.DB.Create(&c).Error)
	}

	require.NoError(t, seedBPJSRateConfigs(db.DB))

	var count int64
	require.NoError(t, db.DB.Model(&bpjs.BPJSRateConfig{}).Count(&count).Error)
	assert.EqualValues(t, 8, count)
	want := map[string]float64{"KESEHATAN": 120_000, "JHT": 400_000, "JP": 105_474}
	assert.Equal(t, want, employeeContributions(t, db, 20_000_000, time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)))
	assert.Equal(t, want, employeeContributions(t, db, 20_000_000, time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)))
}

func TestSeedBPJSRateConfigs_LeavesCompanyOverrideAlone(t *testing.T) {
	db := testutil.NewTestDB(&bpjs.BPJSRateConfig{})
	companyID := uint(1)
	override := &bpjs.BPJSRateConfig{
		CompanyID: &companyID, Type: "JKK", EmployerRate: 0.0174, IsActive: true,
		EffectiveFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	require.NoError(t, db.DB.Create(override).Error)

	require.NoError(t, seedBPJSRateConfigs(db.DB))

	var got bpjs.BPJSRateConfig
	require.NoError(t, db.DB.First(&got, override.ID).Error)
	assert.Equal(t, 0.0174, got.EmployerRate)
	var globals int64
	require.NoError(t, db.DB.Model(&bpjs.BPJSRateConfig{}).Where("type = 'JKK' AND company_id IS NULL").Count(&globals).Error)
	assert.EqualValues(t, 1, globals)
}

func TestSeedPTKPConfigs_CoverPayrollYearsFrom2024(t *testing.T) {
	db := testutil.NewTestDB(&tax.PTKPConfig{})
	require.NoError(t, seedPTKPConfigs(db.DB))
	require.NoError(t, seedPTKPConfigs(db.DB))
	svc := tax.NewService(tax.NewRepository(db.DB))

	want := map[string]float64{
		"TK/0": 54000000, "TK/1": 58500000, "TK/2": 63000000, "TK/3": 67500000,
		"K/0": 58500000, "K/1": 63000000, "K/2": 67500000, "K/3": 72000000,
	}
	for _, year := range []int{2024, 2025, 2026, 2027} {
		for code, amount := range want {
			got, err := svc.CalculateAnnual(testutil.CtxWithTenant(1, 1, false), tax.AnnualTaxInput{Year: year, PTKPCode: code, Months: 12, Gross: 1e8})
			require.NoError(t, err, "%s %d", code, year)
			assert.Equal(t, amount, got.PTKP, "%s %d", code, year)
		}
	}
	var count int64
	require.NoError(t, db.DB.Model(&tax.PTKPConfig{}).Count(&count).Error)
	assert.EqualValues(t, 24, count)
}
