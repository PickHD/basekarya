package tax

type PPh21Result struct {
	TERCategory  string  `json:"ter_category"`
	PTKPCode     string  `json:"ptkp_code"`
	GrossMonthly float64 `json:"gross_monthly"`
	TERRate      float64 `json:"ter_rate"`
	MonthlyPPh21 float64 `json:"monthly_pph21"`
}

// AnnualTaxInput holds an employee's totals for the months worked in a year, including
// the month being settled.
type AnnualTaxInput struct {
	Year     int
	PTKPCode string
	// Months worked in the year, which limits the occupational expense deduction.
	Months int
	Gross  float64
	// PensionContribution is the employee's own JHT and JP contribution.
	PensionContribution float64
	// TaxPaid is the PPh 21 withheld in the months before the one being settled.
	TaxPaid float64
}

type AnnualSettlement struct {
	Gross               float64 `json:"gross"`
	BiayaJabatan        float64 `json:"biaya_jabatan"`
	PensionContribution float64 `json:"pension_contribution"`
	PTKP                float64 `json:"ptkp"`
	PKP                 float64 `json:"pkp"`
	TaxPayable          float64 `json:"tax_payable"`
	TaxPaid             float64 `json:"tax_paid"`
	// TaxDue is withheld in the settled month. A negative amount is refunded.
	TaxDue float64 `json:"tax_due"`
}

type TERBracketFilter struct {
	Category      string
	EffectiveDate string
	Page          int
	Limit         int
}

// TERBracketRequest uses pointers for amounts where 0 is valid, so that a missing
// value is still rejected.
type TERBracketRequest struct {
	Category         string   `json:"category" validate:"required"`
	BracketNumber    int      `json:"bracket_number" validate:"required"`
	MinMonthlySalary *float64 `json:"min_monthly_salary" validate:"required,gte=0"`
	Rate             *float64 `json:"rate" validate:"required,gte=0,lte=1"`
	EffectiveFrom    string   `json:"effective_from" validate:"required"`
	EffectiveUntil   *string  `json:"effective_until"`
}

type PTKPConfigRequest struct {
	Code          string  `json:"code" validate:"required"`
	AnnualAmount  float64 `json:"annual_amount" validate:"required"`
	EffectiveYear int     `json:"effective_year" validate:"required"`
}
