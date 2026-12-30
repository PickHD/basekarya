package user

import (
	"basekarya-backend/internal/modules/department"
	"basekarya-backend/internal/modules/master"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/pkg/constants"
	"time"
)

type User struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	Username           string    `gorm:"uniqueIndex:idx_users_username_company_id;not null" json:"username"`
	// Email is set, in lower case, for company admins. Everyone else has it on the employee record.
	Email              *string   `gorm:"type:varchar(255);uniqueIndex:idx_users_email" json:"-"`
	PasswordHash       string    `json:"-"`
	RoleID             uint      `gorm:"not null" json:"role_id"`
	CompanyID          uint      `gorm:"index;not null" json:"company_id"`
	IsPlatformAdmin    bool      `gorm:"default:false" json:"is_platform_admin"`
	MustChangePassword bool      `json:"must_change_password"`
	IsActive           bool      `gorm:"default:true" json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`

	Role     *rbac.Role `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Employee *Employee  `gorm:"foreignKey:UserID;references:ID" json:"employee,omitempty"`
}

// ContactEmail is the address that may receive a code to reset the password.
func (u *User) ContactEmail() string {
	if u.Email != nil {
		return *u.Email
	}
	if u.Employee != nil {
		return u.Employee.Email
	}
	return ""
}

type Employee struct {
	ID                uint   `gorm:"primaryKey" json:"id"`
	UserID            uint   `gorm:"unique;not null" json:"user_id"`
	CompanyID         uint   `gorm:"index;not null" json:"company_id"`
	DepartmentID      uint   `json:"department_id"`
	ShiftID           uint   `json:"shift_id"`
	NIK               string `gorm:"unique;not null" json:"nik"`
	FullName          string `json:"full_name"`
	PhoneNumber       string `json:"phone_number"`
	ProfilePictureUrl string `json:"profile_picture_url"`
	Position          string `json:"position"`

	BaseSalary float64 `gorm:"type:decimal(15,2);default:0" json:"base_salary"`

	BankName          string `gorm:"type:varchar(50)" json:"bank_name"`
	BankAccountNumber string `gorm:"type:varchar(50)" json:"bank_account_number"`
	BankAccountHolder string `gorm:"type:varchar(100)" json:"bank_account_holder"`

	NPWP             string                  `gorm:"type:varchar(30)" json:"npwp"`
	MaritalStatus    constants.MaritalStatus `gorm:"type:enum('TK','K')" json:"marital_status"`
	DependentsCount  int                     `gorm:"type:tinyint;default:0" json:"dependents_count"`
	Email            string                  `gorm:"type:varchar(255)" json:"email"`

	// JoinDate is the first working day. Payroll starts in that month and prorates its salary.
	// Without it, the employee is taken to have worked since before the first payroll.
	JoinDate *time.Time `gorm:"type:date" json:"join_date"`
	// LastWorkingDate is set when the employee leaves. Payroll settles their PPh 21 in that
	// month and leaves them out afterwards.
	LastWorkingDate *time.Time `gorm:"type:date" json:"last_working_date"`

	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	Department *department.Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	Shift      *master.Shift      `gorm:"foreignKey:ShiftID" json:"shift,omitempty"`
}
