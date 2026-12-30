package user

type UserProfileResponse struct {
	ID                 uint    `json:"id"`
	Username           string  `json:"username"`
	Role               string  `json:"role"`
	FullName           string  `json:"full_name"`
	NIK                string  `json:"nik"`
	DepartmentName     string  `json:"department_name"`
	ShiftName          string  `json:"shift_name"`
	ShiftStartTime     string  `json:"shift_start_time"`
	ShiftEndTime       string  `json:"shift_end_time"`
	PhoneNumber        string  `json:"phone_number"`
	ProfilePictureUrl  string  `json:"profile_picture_url"`
	MustChangePassword bool    `json:"must_change_password"`
	BankName           string  `json:"bank_name"`
	BankAccountNumber  string  `json:"bank_account_number"`
	BankAccountHolder  string  `json:"bank_account_holder"`
	NPWP               string  `json:"npwp"`
	Email              string  `json:"email"`
	BaseSalary         float64 `json:"base_salary"`
	Position           string  `json:"position"`
	MaritalStatus      string  `json:"marital_status"`
	DependentsCount    int     `json:"dependents_count"`
}

type UpdateProfileRequest struct {
	FullName          string `form:"full_name" json:"full_name" validate:"omitempty,min=3,max=100"`
	PhoneNumber       string `form:"phone_number" json:"phone_number" validate:"omitempty,numeric,min=10,max=15"`
	BankName          string `form:"bank_name" json:"bank_name" validate:"omitempty,min=1"`
	BankAccountNumber string `form:"bank_account_number" json:"bank_account_number" validate:"omitempty,min=3"`
	BankAccountHolder string `form:"bank_account_holder" json:"bank_account_holder" validate:"omitempty,min=3"`
	NPWP              string `form:"npwp" json:"npwp" validate:"omitempty,min=12"`
	Email             string `form:"email" json:"email" validate:"omitempty,email"`
	MaritalStatus     string `form:"marital_status" json:"marital_status" validate:"omitempty,oneof=TK K"`
	DependentsCount   *int   `form:"dependents_count" json:"dependents_count" validate:"omitempty,min=0,max=3"`
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6,max=72,nefield=OldPassword"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

type EmployeeListResponse struct {
	ID              uint    `json:"id"`
	FullName        string  `json:"full_name"`
	NIK             string  `json:"nik"`
	Username        string  `json:"username"`
	DepartmentID    uint    `json:"department_id"`
	DepartmentName  string  `json:"department_name"`
	ShiftID         uint    `json:"shift_id"`
	ShiftName       string  `json:"shift_name"`
	RoleID          uint    `json:"role_id"`
	BaseSalary      float64 `json:"base_salary"`
	Email           string  `json:"email"`
	Position        string  `json:"position"`
	MaritalStatus   string  `json:"marital_status"`
	DependentsCount int     `json:"dependents_count"`
	JoinDate        *string `json:"join_date"`
	LastWorkingDate *string `json:"last_working_date"`
}

type CreateEmployeeRequest struct {
	FullName        string  `json:"full_name" validate:"required"`
	NIK             string  `json:"nik" validate:"required"`
	DepartmentID    uint    `json:"department_id" validate:"required"`
	ShiftID         uint    `json:"shift_id" validate:"required"`
	RoleID          uint    `json:"role_id" validate:"required"`
	BaseSalary      float64 `json:"base_salary" validate:"required"`
	Email           string  `json:"email" validate:"required,email"`
	Position        string  `json:"position" validate:"required,min=3,max=100"`
	MaritalStatus   string  `json:"marital_status" validate:"oneof=TK K"`
	DependentsCount *int    `json:"dependents_count" validate:"omitempty,min=0,max=3"`
	// JoinDate is an optional YYYY-MM-DD date.
	JoinDate string `json:"join_date"`
}

type CreateEmployeeResponse struct {
	Username string `json:"username"`
}

type UpdateEmployeeRequest struct {
	FullName        string  `json:"full_name" validate:"omitempty,min=3,max=100"`
	NIK             string  `json:"nik" validate:"omitempty,min=1"`
	DepartmentID    uint    `json:"department_id" validate:"omitempty,min=1"`
	ShiftID         uint    `json:"shift_id" validate:"omitempty,min=1"`
	RoleID          uint    `json:"role_id" validate:"omitempty,min=1"`
	BaseSalary      float64 `json:"base_salary" validate:"omitempty,min=0"`
	Email           string  `json:"email" validate:"omitempty,email"`
	Position        string  `json:"position" validate:"omitempty,min=3,max=100"`
	MaritalStatus   *string `json:"marital_status" validate:"omitempty,oneof=TK K"`
	DependentsCount *int    `json:"dependents_count" validate:"omitempty,min=0,max=3"`
	// JoinDate and LastWorkingDate are YYYY-MM-DD dates. An empty string clears them.
	JoinDate        *string `json:"join_date"`
	LastWorkingDate *string `json:"last_working_date"`
}
