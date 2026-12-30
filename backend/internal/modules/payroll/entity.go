package payroll

import (
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/constants"
	"time"

	"gorm.io/gorm"
)

type Payroll struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	EmployeeID uint           `json:"employee_id"`
	Employee   *user.Employee `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	CompanyID  uint           `gorm:"index;not null" json:"company_id"`
	PeriodDate time.Time      `gorm:"type:date;not null;index" json:"period_date"`

	BaseSalary     float64 `gorm:"type:decimal(15,2)" json:"base_salary"`
	TotalAllowance float64 `gorm:"type:decimal(15,2)" json:"total_allowance"`
	TotalDeduction float64 `gorm:"type:decimal(15,2)" json:"total_deduction"`
	NetSalary      float64 `gorm:"type:decimal(15,2)" json:"net_salary"`

	// PPh 21 figures, summed up when the employee's tax year is settled
	TaxableGross        float64 `gorm:"type:decimal(15,2);not null;default:0" json:"taxable_gross"`
	PensionContribution float64 `gorm:"type:decimal(15,2);not null;default:0" json:"pension_contribution"`
	// PPh21Amount is negative when tax was refunded.
	PPh21Amount     float64 `gorm:"column:pph21_amount;type:decimal(15,2);not null;default:0" json:"pph21_amount"`
	IsTaxSettlement bool    `gorm:"not null;default:false" json:"is_tax_settlement"`

	Status constants.PayrollStatus `gorm:"type:varchar(20);default:'DRAFT'" json:"status"`

	Notes string `gorm:"type:text" json:"notes"`

	Details []PayrollDetail `gorm:"foreignKey:PayrollID;constraint:OnDelete:CASCADE" json:"details,omitempty"`
}

type PayrollDetail struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	PayrollID uint `json:"payroll_id"`
	CompanyID uint `gorm:"index;not null" json:"company_id"`

	Title           string                     `gorm:"type:varchar(150);not null" json:"title"`
	Code            *string                    `gorm:"type:varchar(30)" json:"code"`
	Group           *string                    `gorm:"type:varchar(30)" json:"group"`
	IsEmployerBorne bool                       `gorm:"default:false" json:"is_employer_borne"`
	Type            constants.PayrollDetailType `gorm:"type:varchar(20);not null" json:"type"`

	Amount float64 `gorm:"type:decimal(15,2);not null" json:"amount"`
}

// TaxOpeningBalance holds the income and PPh 21 of months in a year that this employer
// paid outside the system.
type TaxOpeningBalance struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	CompanyID  uint `gorm:"index;not null" json:"company_id"`
	EmployeeID uint `gorm:"uniqueIndex:uq_pph21_opening_balance;not null" json:"employee_id"`
	Year       int  `gorm:"uniqueIndex:uq_pph21_opening_balance;not null" json:"year"`

	FromMonth  int `gorm:"not null" json:"from_month"`
	UntilMonth int `gorm:"not null" json:"until_month"`

	TaxableGross        float64 `gorm:"type:decimal(15,2);not null" json:"taxable_gross"`
	PensionContribution float64 `gorm:"type:decimal(15,2);not null" json:"pension_contribution"`
	PPh21Amount         float64 `gorm:"column:pph21_amount;type:decimal(15,2);not null" json:"pph21_amount"`
}

func (TaxOpeningBalance) TableName() string { return "pph21_opening_balances" }

// TaxRecord is the PPh 21 part of a payroll.
type TaxRecord struct {
	EmployeeID          uint
	PeriodDate          time.Time
	TaxableGross        float64
	PensionContribution float64
	PPh21Amount         float64 `gorm:"column:pph21_amount"`
	IsTaxSettlement     bool
}
