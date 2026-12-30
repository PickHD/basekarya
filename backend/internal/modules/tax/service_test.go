package tax

import (
	"basekarya-backend/pkg/constants"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var testPeriod = time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

func newMockRepo() *mockRepo {
	return &mockRepo{}
}

func stubCategoryABrackets() []TERBracket {
	return []TERBracket{
		{Category: "A", BracketNumber: 1, MinMonthlySalary: 0, Rate: 0.0, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Category: "A", BracketNumber: 2, MinMonthlySalary: 5400000, Rate: 0.0025, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Category: "A", BracketNumber: 3, MinMonthlySalary: 10000000, Rate: 0.01, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Category: "A", BracketNumber: 4, MinMonthlySalary: 15000000, Rate: 0.02, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Category: "A", BracketNumber: 5, MinMonthlySalary: 100000000, Rate: 0.15, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func stubCategoryBBrackets() []TERBracket {
	return []TERBracket{
		{Category: "B", BracketNumber: 1, MinMonthlySalary: 0, Rate: 0.0, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Category: "B", BracketNumber: 2, MinMonthlySalary: 6200000, Rate: 0.0075, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func stubCategoryCBrackets() []TERBracket {
	return []TERBracket{
		{Category: "C", BracketNumber: 1, MinMonthlySalary: 0, Rate: 0.0, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{Category: "C", BracketNumber: 2, MinMonthlySalary: 5000000, Rate: 0.02, EffectiveFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
	}
}

func TestCalculateTER_CategoryA_Single(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	brackets := stubCategoryABrackets()
	m.On("FindTERBrackets", ctx, "A", testPeriod).Return(brackets, nil)

	result, err := svc.CalculateTER(ctx, 12000000, constants.MaritalStatusSingle, 0, testPeriod)
	assert.NoError(t, err)
	assert.Equal(t, "A", result.TERCategory)
	assert.Equal(t, "TK/0", result.PTKPCode)
	assert.Equal(t, float64(12000000), result.GrossMonthly)
	assert.Equal(t, float64(0.01), result.TERRate)
	assert.Equal(t, float64(120000), result.MonthlyPPh21)
	m.AssertExpectations(t)
}

func TestCalculateTER_HighestBracket(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	brackets := stubCategoryABrackets()
	m.On("FindTERBrackets", ctx, "A", testPeriod).Return(brackets, nil)

	result, err := svc.CalculateTER(ctx, 200000000, constants.MaritalStatusSingle, 0, testPeriod)
	assert.NoError(t, err)
	assert.Equal(t, float64(0.15), result.TERRate)
	m.AssertExpectations(t)
}

func TestCalculateTER_ExactBoundaryUsesLowerBracket(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	brackets := stubCategoryABrackets()
	m.On("FindTERBrackets", ctx, "A", testPeriod).Return(brackets, nil)

	result, err := svc.CalculateTER(ctx, 5400000, constants.MaritalStatusSingle, 0, testPeriod)
	assert.NoError(t, err)
	assert.Equal(t, float64(0), result.TERRate)
	assert.Equal(t, float64(0), result.MonthlyPPh21)
	m.AssertExpectations(t)
}

func TestCalculateTER_CategoryB(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	brackets := stubCategoryBBrackets()
	m.On("FindTERBrackets", ctx, "B", testPeriod).Return(brackets, nil)

	result, err := svc.CalculateTER(ctx, 7000000, constants.MaritalStatusMarried, 1, testPeriod)
	assert.NoError(t, err)
	assert.Equal(t, "B", result.TERCategory)
	assert.Equal(t, "K/1", result.PTKPCode)
	assert.Equal(t, float64(0.0075), result.TERRate)
	m.AssertExpectations(t)
}

func TestCalculateTER_CategoryC(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	brackets := stubCategoryCBrackets()
	m.On("FindTERBrackets", ctx, "C", testPeriod).Return(brackets, nil)

	result, err := svc.CalculateTER(ctx, 5000000, constants.MaritalStatusMarried, 3, testPeriod)
	assert.NoError(t, err)
	assert.Equal(t, "C", result.TERCategory)
	assert.Equal(t, "K/3", result.PTKPCode)
	m.AssertExpectations(t)
}

func TestCalculateTER_NoBrackets(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	m.On("FindTERBrackets", ctx, "A", testPeriod).Return([]TERBracket{}, nil)

	_, err := svc.CalculateTER(ctx, 10000000, constants.MaritalStatusSingle, 0, testPeriod)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Tarif TER kategori A belum diatur")
	assert.ErrorIs(t, err, ErrRatesNotFound)
	m.AssertExpectations(t)
}

func TestCalculateTER_RepoError(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	m.On("FindTERBrackets", ctx, "A", testPeriod).Return(nil, errors.New("db error"))

	_, err := svc.CalculateTER(ctx, 10000000, constants.MaritalStatusSingle, 0, testPeriod)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to find TER brackets")
	m.AssertExpectations(t)
}

func TestPTKPCode(t *testing.T) {
	tests := []struct {
		status     constants.MaritalStatus
		dependents int
		expected   string
	}{
		{constants.MaritalStatusSingle, 0, "TK/0"},
		{constants.MaritalStatusSingle, 1, "TK/1"},
		{constants.MaritalStatusSingle, 3, "TK/3"},
		{constants.MaritalStatusSingle, 5, "TK/3"},
		{constants.MaritalStatusMarried, 0, "K/0"},
		{constants.MaritalStatusMarried, 1, "K/1"},
		{constants.MaritalStatusMarried, 2, "K/2"},
		{constants.MaritalStatusMarried, 3, "K/3"},
		{constants.MaritalStatusMarried, 5, "K/3"},
		{"", 2, "TK/2"},
	}
	for _, tt := range tests {
		result := PTKPCode(tt.status, tt.dependents)
		assert.Equal(t, tt.expected, result, "status=%s deps=%d", tt.status, tt.dependents)
	}
}

func TestDeriveTERCategory(t *testing.T) {
	tests := []struct {
		ptkpCode string
		expected string
	}{
		{"TK/0", "A"},
		{"TK/1", "A"},
		{"K/0", "A"},
		{"TK/2", "B"},
		{"TK/3", "B"},
		{"K/1", "B"},
		{"K/2", "B"},
		{"K/3", "C"},
		{"K/4", "A"},
		{"UNKNOWN", "A"},
	}
	for _, tt := range tests {
		result := deriveTERCategory(tt.ptkpCode)
		assert.Equal(t, tt.expected, result, "ptkpCode=%s", tt.ptkpCode)
	}
}

func TestFindTERRate(t *testing.T) {
	brackets := stubCategoryABrackets()

	tests := []struct {
		gross    float64
		expected float64
	}{
		{0, 0.0},
		{3000000, 0.0},
		{5400000, 0.0},
		{5400001, 0.0025},
		{7000000, 0.0025},
		{10000000, 0.0025},
		{10000001, 0.01},
		{12000000, 0.01},
		{15000000, 0.01},
		{15000001, 0.02},
		{50000000, 0.02},
		{100000000, 0.02},
		{100000001, 0.15},
		{200000000, 0.15},
	}
	for _, tt := range tests {
		rate := findTERRate(brackets, tt.gross)
		assert.Equal(t, tt.expected, rate, "gross=%.0f", tt.gross)
	}
}

func TestCalculateProgressiveTax(t *testing.T) {
	tests := []struct {
		pkp      float64
		expected float64
	}{
		{0, 0},
		{50000000, 2500000},
		{60000000, 3000000},
		{100000000, 9000000},
		{250000000, 31500000},
		{500000000, 94000000},
		{1000000000, 244000000},
	}
	for _, tt := range tests {
		result := calculateProgressiveTax(tt.pkp)
		assert.Equal(t, tt.expected, result, "pkp=%.0f", tt.pkp)
	}
}

// The cases are the worked examples in the annex of PMK 168/2023.
func TestCalculateAnnual_RegulationExamples(t *testing.T) {
	ptkps := []PTKPConfig{
		{Code: "TK/0", AnnualAmount: 54000000, EffectiveYear: 2024},
		{Code: "K/0", AnnualAmount: 58500000, EffectiveYear: 2024},
	}
	tests := []struct {
		name string
		in   AnnualTaxInput
		want AnnualSettlement
	}{
		{
			// Example I.1. Zakat has the same effect as the pension contribution, so the
			// two are added up: 1,200,000 + 2,400,000.
			name: "full year",
			in:   AnnualTaxInput{Year: 2024, PTKPCode: "K/0", Months: 12, Gross: 450960000, PensionContribution: 3600000, TaxPaid: 50120000},
			want: AnnualSettlement{
				Gross: 450960000, BiayaJabatan: 6000000, PensionContribution: 3600000, PTKP: 58500000,
				PKP: 382860000, TaxPayable: 64715000, TaxPaid: 50120000, TaxDue: 14595000,
			},
		},
		{
			name: "joined in September", // example I.2.1.1
			in:   AnnualTaxInput{Year: 2024, PTKPCode: "TK/0", Months: 4, Gross: 62000000, PensionContribution: 400000, TaxPaid: 3255000},
			want: AnnualSettlement{
				Gross: 62000000, BiayaJabatan: 2000000, PensionContribution: 400000, PTKP: 54000000,
				PKP: 5600000, TaxPayable: 280000, TaxPaid: 3255000, TaxDue: -2975000,
			},
		},
		{
			name: "left after August", // example I.2.2.1
			in:   AnnualTaxInput{Year: 2024, PTKPCode: "TK/0", Months: 8, Gross: 140000000, PensionContribution: 800000, TaxPaid: 9800000},
			want: AnnualSettlement{
				Gross: 140000000, BiayaJabatan: 4000000, PensionContribution: 800000, PTKP: 54000000,
				PKP: 81200000, TaxPayable: 6180000, TaxPaid: 9800000, TaxDue: -3620000,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newMockRepo()
			m.On("FindPTKPByYear", mock.Anything, 2024).Return(ptkps, nil)

			got, err := NewService(m).CalculateAnnual(context.Background(), tt.in)

			assert.NoError(t, err)
			assert.Equal(t, &tt.want, got)
		})
	}
}

func TestCalculateAnnual_IncomeBelowPTKPRefundsAllTax(t *testing.T) {
	m := newMockRepo()
	m.On("FindPTKPByYear", mock.Anything, 2026).Return([]PTKPConfig{{Code: "TK/0", AnnualAmount: 54000000}}, nil)

	got, err := NewService(m).CalculateAnnual(context.Background(), AnnualTaxInput{Year: 2026, PTKPCode: "TK/0", Months: 2, Gross: 20000000, TaxPaid: 200000})

	assert.NoError(t, err)
	assert.Zero(t, got.PKP)
	assert.Zero(t, got.TaxPayable)
	assert.Equal(t, float64(-200000), got.TaxDue)
}

func TestCalculateAnnual_RoundsTaxableIncomeDownToThousands(t *testing.T) {
	m := newMockRepo()
	m.On("FindPTKPByYear", mock.Anything, 2026).Return([]PTKPConfig{{Code: "TK/0", AnnualAmount: 54000000}}, nil)

	got, err := NewService(m).CalculateAnnual(context.Background(), AnnualTaxInput{Year: 2026, PTKPCode: "TK/0", Months: 12, Gross: 120001999})

	assert.NoError(t, err)
	assert.Equal(t, float64(60001000), got.PKP)
	assert.Equal(t, float64(3000150), got.TaxPayable)
}

func TestCalculateAnnual_UsesLatestPTKP(t *testing.T) {
	m := newMockRepo()
	m.On("FindPTKPByYear", mock.Anything, 2027).Return([]PTKPConfig{
		{Code: "TK/0", AnnualAmount: 54000000, EffectiveYear: 2024},
		{Code: "TK/0", AnnualAmount: 60000000, EffectiveYear: 2026},
	}, nil)

	got, err := NewService(m).CalculateAnnual(context.Background(), AnnualTaxInput{Year: 2027, PTKPCode: "TK/0", Months: 12, Gross: 120000000})

	assert.NoError(t, err)
	assert.Equal(t, float64(60000000), got.PTKP)
}

func TestCalculateAnnual_PTKPNotFound(t *testing.T) {
	m := newMockRepo()
	m.On("FindPTKPByYear", mock.Anything, 2026).Return([]PTKPConfig{}, nil)

	_, err := NewService(m).CalculateAnnual(context.Background(), AnnualTaxInput{Year: 2026, PTKPCode: "K/1", Months: 12, Gross: 200000000})

	assert.ErrorIs(t, err, ErrRatesNotFound)
	assert.ErrorContains(t, err, "K/1")
	assert.ErrorContains(t, err, "2026")
}

func TestCalculateAnnual_RepoError(t *testing.T) {
	m := newMockRepo()
	m.On("FindPTKPByYear", mock.Anything, 2026).Return(nil, errors.New("db error"))

	_, err := NewService(m).CalculateAnnual(context.Background(), AnnualTaxInput{Year: 2026, PTKPCode: "K/1", Months: 12})

	assert.ErrorContains(t, err, "failed to find PTKP configs")
	assert.NotErrorIs(t, err, ErrRatesNotFound)
}

func TestService_CRUD_TERBracket(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	req := &TERBracketRequest{
		Category: "A", BracketNumber: 1, MinMonthlySalary: new(float64), Rate: new(float64),
		EffectiveFrom: "2026-01-01",
	}
	m.On("CreateTERBracket", ctx, mock.AnythingOfType("*tax.TERBracket")).Return(nil)
	err := svc.CreateTERBracket(ctx, req)
	assert.NoError(t, err)

	m.On("FindTERBracketByID", ctx, uint(1)).Return(&TERBracket{ID: 1, Category: "A"}, nil)
	found, err := svc.GetTERBracketByID(ctx, 1)
	assert.NoError(t, err)
	assert.Equal(t, "A", found.Category)

	m.On("FindTERBracketByID", ctx, uint(1)).Return(&TERBracket{ID: 1, Category: "A"}, nil)
	m.On("UpdateTERBracket", ctx, mock.AnythingOfType("*tax.TERBracket")).Return(nil)
	err = svc.UpdateTERBracket(ctx, 1, req)
	assert.NoError(t, err)

	m.On("DeleteTERBracket", ctx, uint(1)).Return(nil)
	err = svc.DeleteTERBracket(ctx, 1)
	assert.NoError(t, err)

	m.AssertExpectations(t)
}

func TestService_CRUD_TERBracket_InvalidDate(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	req := &TERBracketRequest{
		Category: "A", BracketNumber: 1, MinMonthlySalary: new(float64), Rate: new(float64),
		EffectiveFrom: "not-a-date",
	}
	err := svc.CreateTERBracket(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Format tanggal mulai berlaku tidak valid")
}

func TestService_CRUD_PTKPConfig(t *testing.T) {
	m := newMockRepo()
	svc := NewService(m)
	ctx := context.Background()

	req := &PTKPConfigRequest{Code: "TK/0", AnnualAmount: 54000000, EffectiveYear: 2026}
	m.On("CreatePTKPConfig", ctx, mock.AnythingOfType("*tax.PTKPConfig")).Return(nil)
	err := svc.CreatePTKPConfig(ctx, req)
	assert.NoError(t, err)

	m.On("FindPTKPConfigByID", ctx, uint(1)).Return(&PTKPConfig{ID: 1, Code: "TK/0"}, nil)
	found, err := svc.GetPTKPConfigByID(ctx, 1)
	assert.NoError(t, err)
	assert.Equal(t, "TK/0", found.Code)

	m.On("FindPTKPConfigByID", ctx, uint(1)).Return(&PTKPConfig{ID: 1, Code: "TK/0"}, nil)
	m.On("UpdatePTKPConfig", ctx, mock.AnythingOfType("*tax.PTKPConfig")).Return(nil)
	err = svc.UpdatePTKPConfig(ctx, 1, req)
	assert.NoError(t, err)

	m.On("DeletePTKPConfig", ctx, uint(1)).Return(nil)
	err = svc.DeletePTKPConfig(ctx, 1)
	assert.NoError(t, err)

	m.AssertExpectations(t)
}
