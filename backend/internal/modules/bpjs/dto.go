package bpjs

type BPJSComponent struct {
	Type            string  `json:"type"`
	Code            string  `json:"code"`
	EmployeeAmount  float64 `json:"employee_amount"`
	EmployerAmount  float64 `json:"employer_amount"`
	IsEmployerBorne bool    `json:"is_employer_borne"`
	MaxCap          float64 `json:"max_cap,omitempty"`
}

// TaxableAmount returns the part of the component that counts as employee income for PPh 21.
// PMK 168/2023 taxes employer-paid work accident, death and health premiums (article 5),
// but not employer-paid old-age and pension contributions (article 7).
func (c BPJSComponent) TaxableAmount() float64 {
	switch c.Type {
	case "KESEHATAN", "JKK", "JKM":
		return c.EmployerAmount
	default:
		return 0
	}
}

// PensionContribution returns the employee's own JHT or JP contribution, which is deducted
// from the annual income for PPh 21 (PMK 168/2023, article 10).
func (c BPJSComponent) PensionContribution() float64 {
	switch c.Type {
	case "JHT", "JP":
		return c.EmployeeAmount
	default:
		return 0
	}
}

// BPJSRateConfigRequest uses pointers for the rates because 0 is valid (employees do not
// pay JKK and JKM), while a missing rate must still be rejected.
type BPJSRateConfigRequest struct {
	Type              string   `json:"type" validate:"required"`
	EmployeeRate      *float64 `json:"employee_rate" validate:"required,gte=0,lte=1"`
	EmployerRate      *float64 `json:"employer_rate" validate:"required,gte=0,lte=1"`
	MaxSalaryCap      *float64 `json:"max_salary_cap" validate:"omitempty,gte=0"`
	IndustryRiskLevel *string  `json:"industry_risk_level"`
	IsActive          bool     `json:"is_active"`
	EffectiveFrom     string   `json:"effective_from" validate:"required"`
	EffectiveUntil    *string  `json:"effective_until"`
}

type BPJSRateConfigFilter struct {
	Type     string
	IsActive *bool
	Page     int
	Limit    int
}
