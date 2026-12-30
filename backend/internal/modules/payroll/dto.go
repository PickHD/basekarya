package payroll

import (
	"basekarya-backend/pkg/constants"
	"time"
)

type GenerateRequest struct {
	Month int `json:"month" validate:"required,min=1,max=12"`
	Year  int `json:"year" validate:"required,min=2024"`
	// AllowIncompleteYear confirms that employees with missing months did not work for the
	// company in those months.
	AllowIncompleteYear bool `json:"allow_incomplete_year"`
}

type DeleteDraftsRequest struct {
	Month int `query:"month" validate:"required,min=1,max=12"`
	Year  int `query:"year" validate:"required,min=2024"`
}

type DeleteDraftsResponse struct {
	DeletedCount int64 `json:"deleted_count"`
	// Warnings name the employees whose draft was kept.
	Warnings []string `json:"warnings"`
}

type IncompleteTaxYear struct {
	EmployeeID    uint   `json:"employee_id"`
	EmployeeName  string `json:"employee_name"`
	EmployeeNIK   string `json:"employee_nik"`
	MissingMonths []int  `json:"missing_months"`
}

type TaxOpeningBalanceRequest struct {
	EmployeeID          uint     `json:"employee_id" validate:"required"`
	Year                int      `json:"year" validate:"required,min=2024"`
	FromMonth           int      `json:"from_month" validate:"required,min=1,max=11"`
	UntilMonth          int      `json:"until_month" validate:"required,max=11,gtefield=FromMonth"`
	TaxableGross        float64  `json:"taxable_gross" validate:"required,gt=0"`
	PensionContribution *float64 `json:"pension_contribution" validate:"required,gte=0"`
	PPh21Amount         *float64 `json:"pph21_amount" validate:"required,gte=0"`
}

// TaxOpeningBalanceResponse lists an employee with their opening balance, if there is one.
type TaxOpeningBalanceResponse struct {
	EmployeeID   uint               `json:"employee_id"`
	EmployeeName string             `json:"employee_name"`
	EmployeeNIK  string             `json:"employee_nik"`
	Balance      *TaxOpeningBalance `json:"balance"`
}

type GenerateResponse struct {
	SuccessCount int `json:"success_count"`
	Month        int `json:"month"`
	Year         int `json:"year"`
	// Warnings are problems that did not stop the payroll but need attention.
	Warnings []string `json:"warnings"`
}

type PayrollFilter struct {
	Page    int    `json:"page"`
	Limit   int    `json:"limit"`
	Month   int    `json:"month"`
	Year    int    `json:"year"`
	Keyword string `json:"keyword"`
}

type PayrollListResponse struct {
	ID           uint      `json:"id"`
	EmployeeName string    `json:"employee_name"`
	EmployeeNIK  string    `json:"employee_nik"`
	PeriodDate   string    `json:"period_date"`
	NetSalary    float64   `json:"net_salary"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type PayrollDetailResponse struct {
	ID                        uint      `json:"id"`
	EmployeeID                uint      `json:"employee_id"`
	EmployeeName              string    `json:"employee_name"`
	EmployeeNIK               string    `json:"employee_nik"`
	EmployeeBankNumber        string    `json:"employee_bank_number"`
	EmployeeBankName          string    `json:"employee_bank_name"`
	EmployeeBankAccountHolder string    `json:"employee_bank_account_holder"`
	PeriodDate                string    `json:"period_date"`
	BaseSalary                float64   `json:"base_salary"`
	TotalAllowance            float64   `json:"total_allowance"`
	TotalDeduction            float64   `json:"total_deduction"`
	NetSalary                 float64   `json:"net_salary"`
	Status                    string    `json:"status"`
	CreatedAt                 time.Time `json:"created_at"`
	Details                   []Detail  `json:"details"`
}

type Detail struct {
	ID        uint `json:"id"`
	PayrollID uint `json:"payroll_id"`

	Title string `json:"title"`

	Type constants.PayrollDetailType `json:"type"`

	Amount float64 `json:"amount"`

	// IsEmployerBorne marks amounts the company pays on top of the salary. They are not
	// part of TotalAllowance or NetSalary.
	IsEmployerBorne bool `json:"is_employer_borne"`
}
