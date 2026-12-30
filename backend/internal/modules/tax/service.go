package tax

import (
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"context"
	"fmt"
	"math"
	"time"
)

type Service interface {
	CalculateTER(ctx context.Context, grossMonthlyIncome float64, maritalStatus constants.MaritalStatus, dependentsCount int, effectiveDate time.Time) (*PPh21Result, error)
	CalculateAnnual(ctx context.Context, in AnnualTaxInput) (*AnnualSettlement, error)
	CreateTERBracket(ctx context.Context, req *TERBracketRequest) error
	GetTERBracketByID(ctx context.Context, id uint) (*TERBracket, error)
	UpdateTERBracket(ctx context.Context, id uint, req *TERBracketRequest) error
	DeleteTERBracket(ctx context.Context, id uint) error
	ListTERBrackets(ctx context.Context, filter TERBracketFilter) ([]TERBracket, int64, error)
	CreatePTKPConfig(ctx context.Context, req *PTKPConfigRequest) error
	GetPTKPConfigByID(ctx context.Context, id uint) (*PTKPConfig, error)
	UpdatePTKPConfig(ctx context.Context, id uint, req *PTKPConfigRequest) error
	DeletePTKPConfig(ctx context.Context, id uint) error
	ListPTKPConfigs(ctx context.Context, year int) ([]PTKPConfig, int64, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

// ErrRatesNotFound means the rates or thresholds for the period are not configured.
var ErrRatesNotFound = apperror.Unprocessable("Tarif pajak belum diatur")

func (s *service) CalculateTER(ctx context.Context, grossMonthlyIncome float64, maritalStatus constants.MaritalStatus, dependentsCount int, effectiveDate time.Time) (*PPh21Result, error) {
	ptkpCode := PTKPCode(maritalStatus, dependentsCount)
	terCategory := deriveTERCategory(ptkpCode)

	brackets, err := s.repo.FindTERBrackets(ctx, terCategory, effectiveDate)
	if err != nil {
		return nil, fmt.Errorf("failed to find TER brackets: %w", err)
	}

	deduped := deduplicateBrackets(brackets)

	if len(deduped) == 0 {
		return nil, ErrRatesNotFound.With("Tarif TER kategori %s belum diatur", terCategory)
	}

	rate := findTERRate(deduped, grossMonthlyIncome)
	monthlyPPh21 := math.Round(grossMonthlyIncome * rate)

	return &PPh21Result{
		TERCategory:  terCategory,
		PTKPCode:     ptkpCode,
		GrossMonthly: grossMonthlyIncome,
		TERRate:      rate,
		MonthlyPPh21: monthlyPPh21,
	}, nil
}

// CalculateAnnual settles PPh 21 in an employee's last tax month: December, or the month
// they leave (PMK 168/2023, annex part I.2).
func (s *service) CalculateAnnual(ctx context.Context, in AnnualTaxInput) (*AnnualSettlement, error) {
	configs, err := s.repo.FindPTKPByYear(ctx, in.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to find PTKP configs: %w", err)
	}
	var ptkp float64
	found := false
	for _, c := range configs { // oldest first, so the latest amount wins
		if c.Code == in.PTKPCode {
			ptkp, found = c.AnnualAmount, true
		}
	}
	if !found {
		return nil, ErrRatesNotFound.With("PTKP status %s tahun %d belum diatur", in.PTKPCode, in.Year)
	}

	biayaJabatan := math.Round(math.Min(in.Gross*0.05, 500000*float64(in.Months)))
	net := in.Gross - biayaJabatan - in.PensionContribution
	// Round to cents first, so that floating point noise cannot drop a full thousand.
	taxable := math.Round(math.Max(0, net-ptkp)*100) / 100
	pkp := math.Floor(taxable/1000) * 1000
	taxPayable := calculateProgressiveTax(pkp)

	return &AnnualSettlement{
		Gross:               in.Gross,
		BiayaJabatan:        biayaJabatan,
		PensionContribution: in.PensionContribution,
		PTKP:                ptkp,
		PKP:                 pkp,
		TaxPayable:          taxPayable,
		TaxPaid:             in.TaxPaid,
		TaxDue:              taxPayable - in.TaxPaid,
	}, nil
}

func (s *service) CreateTERBracket(ctx context.Context, req *TERBracketRequest) error {
	from, err := time.Parse("2006-01-02", req.EffectiveFrom)
	if err != nil {
		return apperror.BadRequest("Format tanggal mulai berlaku tidak valid")
	}
	companyID := utils.GetCompanyIDFromCtx(ctx)
	b := &TERBracket{
		Category: req.Category, BracketNumber: req.BracketNumber,
		MinMonthlySalary: *req.MinMonthlySalary, Rate: *req.Rate,
		EffectiveFrom: from,
	}
	if companyID > 0 {
		b.CompanyID = &companyID
	}
	if req.EffectiveUntil != nil {
		until, err := time.Parse("2006-01-02", *req.EffectiveUntil)
		if err != nil {
			return apperror.BadRequest("Format tanggal akhir berlaku tidak valid")
		}
		b.EffectiveUntil = &until
	}
	return s.repo.CreateTERBracket(ctx, b)
}

func (s *service) GetTERBracketByID(ctx context.Context, id uint) (*TERBracket, error) {
	return s.repo.FindTERBracketByID(ctx, id)
}

func (s *service) UpdateTERBracket(ctx context.Context, id uint, req *TERBracketRequest) error {
	bracket, err := s.repo.FindTERBracketByID(ctx, id)
	if err != nil {
		return err
	}
	bracket.Category = req.Category
	bracket.BracketNumber = req.BracketNumber
	bracket.MinMonthlySalary = *req.MinMonthlySalary
	bracket.Rate = *req.Rate
	from, err := time.Parse("2006-01-02", req.EffectiveFrom)
	if err != nil {
		return apperror.BadRequest("Format tanggal mulai berlaku tidak valid")
	}
	bracket.EffectiveFrom = from
	if req.EffectiveUntil != nil {
		until, err := time.Parse("2006-01-02", *req.EffectiveUntil)
		if err != nil {
			return apperror.BadRequest("Format tanggal akhir berlaku tidak valid")
		}
		bracket.EffectiveUntil = &until
	} else {
		bracket.EffectiveUntil = nil
	}
	return s.repo.UpdateTERBracket(ctx, bracket)
}

func (s *service) DeleteTERBracket(ctx context.Context, id uint) error {
	return s.repo.DeleteTERBracket(ctx, id)
}

func (s *service) ListTERBrackets(ctx context.Context, filter TERBracketFilter) ([]TERBracket, int64, error) {
	brackets, _, err := s.repo.ListTERBrackets(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	deduped := deduplicateBrackets(brackets)
	return deduped, int64(len(deduped)), nil
}

func (s *service) CreatePTKPConfig(ctx context.Context, req *PTKPConfigRequest) error {
	ptkp := &PTKPConfig{Code: req.Code, AnnualAmount: req.AnnualAmount, EffectiveYear: req.EffectiveYear}
	return s.repo.CreatePTKPConfig(ctx, ptkp)
}

func (s *service) GetPTKPConfigByID(ctx context.Context, id uint) (*PTKPConfig, error) {
	return s.repo.FindPTKPConfigByID(ctx, id)
}

func (s *service) UpdatePTKPConfig(ctx context.Context, id uint, req *PTKPConfigRequest) error {
	ptkp, err := s.repo.FindPTKPConfigByID(ctx, id)
	if err != nil {
		return err
	}
	ptkp.Code = req.Code
	ptkp.AnnualAmount = req.AnnualAmount
	ptkp.EffectiveYear = req.EffectiveYear
	return s.repo.UpdatePTKPConfig(ctx, ptkp)
}

func (s *service) DeletePTKPConfig(ctx context.Context, id uint) error {
	return s.repo.DeletePTKPConfig(ctx, id)
}

func (s *service) ListPTKPConfigs(ctx context.Context, year int) ([]PTKPConfig, int64, error) {
	return s.repo.ListPTKPConfigs(ctx, year)
}

func deduplicateBrackets(brackets []TERBracket) []TERBracket {
	seen := make(map[int]bool)
	var result []TERBracket
	for i := len(brackets) - 1; i >= 0; i-- {
		if !seen[brackets[i].BracketNumber] {
			seen[brackets[i].BracketNumber] = true
			result = append([]TERBracket{brackets[i]}, result...)
		}
	}
	return result
}

// PTKPCode returns the non-taxable income status, such as K/2. The law counts at most
// three dependents.
func PTKPCode(maritalStatus constants.MaritalStatus, dependents int) string {
	capped := dependents
	if capped > 3 {
		capped = 3
	}
	if maritalStatus == "" {
		maritalStatus = constants.MaritalStatusSingle
	}
	return fmt.Sprintf("%s/%d", maritalStatus, capped)
}

func deriveTERCategory(ptkpCode string) string {
	switch ptkpCode {
	case "TK/0", "TK/1", "K/0":
		return "A"
	case "TK/2", "TK/3", "K/1", "K/2":
		return "B"
	case "K/3":
		return "C"
	default:
		return "A"
	}
}

// findTERRate treats MinMonthlySalary as an exclusive lower bound: PP 58/2023
// defines each bracket as "above X up to and including Y".
func findTERRate(brackets []TERBracket, grossIncome float64) float64 {
	var matchedRate float64
	for _, b := range brackets {
		if grossIncome > b.MinMonthlySalary {
			matchedRate = b.Rate
		} else {
			break
		}
	}
	return matchedRate
}

func calculateProgressiveTax(pkp float64) float64 {
	if pkp <= 0 {
		return 0
	}
	type bracket struct {
		limit, rate float64
	}
	brackets := []bracket{
		{60000000, 0.05},
		{250000000, 0.15},
		{500000000, 0.25},
		{5000000000, 0.30},
	}
	var totalTax, prevLimit float64
	remaining := pkp
	for _, b := range brackets {
		if remaining <= 0 {
			break
		}
		taxable := math.Min(remaining, b.limit-prevLimit)
		totalTax += taxable * b.rate
		remaining -= taxable
		prevLimit = b.limit
	}
	if remaining > 0 {
		totalTax += remaining * 0.35
	}
	return math.Floor(totalTax)
}
