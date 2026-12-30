package user

import (
	"basekarya-backend/internal/config"
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"time"

	"github.com/redis/go-redis/v9"
)

type Service interface {
	GetProfile(userID uint) (*UserProfileResponse, error)
	UpdateProfile(ctx context.Context, userID uint, req *UpdateProfileRequest, file *multipart.FileHeader) error
	ChangePassword(ctx context.Context, userID uint, req *ChangePasswordRequest) error
	GetAllEmployees(ctx context.Context, page, limit int, search string) ([]EmployeeListResponse, *response.Meta, error)
	CreateEmployee(ctx context.Context, req *CreateEmployeeRequest) (*CreateEmployeeResponse, error)
	UpdateEmployee(ctx context.Context, id uint, req *UpdateEmployeeRequest) error
	DeleteEmployee(ctx context.Context, id uint) error

	FindApprovalUsers(ctx context.Context, permissionApprovalName string) ([]uint, error)
}

type service struct {
	repo               Repository
	bcrypt             Hasher
	storage            StorageProvider
	cache              CacheProvider
	leaveGenerator     LeaveBalanceGenerator
	transactionManager infrastructure.TransactionManager
	subscription       SubscriptionProvider
	email              EmailProvider
}

// These mean the ID does not exist in the company of the caller.
var (
	ErrRoleNotFound       = errors.New("role not found")
	ErrDepartmentNotFound = errors.New("department not found")
	ErrShiftNotFound      = errors.New("shift not found")
)

// ErrInvalidEmploymentDate means the join date or last working date cannot be used.
var ErrInvalidEmploymentDate = errors.New("invalid employment date")

func NewService(repo Repository, bcrypt Hasher, storage StorageProvider, cache CacheProvider, leaveGenerator LeaveBalanceGenerator, transactionManager infrastructure.TransactionManager, subscription SubscriptionProvider, email EmailProvider) Service {
	return &service{repo, bcrypt, storage, cache, leaveGenerator, transactionManager, subscription, email}
}

func (s *service) GetProfile(userID uint) (*UserProfileResponse, error) {
	cacheKey := fmt.Sprintf(constants.USER_CACHE_KEY, userID)

	cacheData, err := s.cache.Get(context.Background(), cacheKey)
	if err == redis.Nil {
		user, err := s.repo.FindByID(context.Background(), userID)
		if err != nil {
			return nil, err
		}

		resp := &UserProfileResponse{
			ID:                 user.ID,
			Username:           user.Username,
			MustChangePassword: user.MustChangePassword,
		}

		if user.Role != nil {
			resp.Role = user.Role.Name
		}

		if user.Employee != nil {
			resp.FullName = user.Employee.FullName
			resp.NIK = user.Employee.NIK
			resp.PhoneNumber = user.Employee.PhoneNumber
			resp.ProfilePictureUrl = user.Employee.ProfilePictureUrl
			resp.BankName = user.Employee.BankName
			resp.BaseSalary = user.Employee.BaseSalary
			resp.BankAccountNumber = user.Employee.BankAccountNumber
			resp.BankAccountHolder = user.Employee.BankAccountHolder
			resp.NPWP = user.Employee.NPWP
			resp.Email = user.Employee.Email
			resp.Position = user.Employee.Position
			resp.MaritalStatus = string(user.Employee.MaritalStatus)
			resp.DependentsCount = user.Employee.DependentsCount

			if user.Employee.Department != nil {
				resp.DepartmentName = user.Employee.Department.Name
			}
			if user.Employee.Shift != nil {
				resp.ShiftName = user.Employee.Shift.Name
				resp.ShiftStartTime = user.Employee.Shift.StartTime
				resp.ShiftEndTime = user.Employee.Shift.EndTime
			}
		} else {
			resp.FullName = "Super Administrator"
		}

		parsedData, err := json.Marshal(resp)
		if err != nil {
			return nil, err
		}

		err = s.cache.Set(context.Background(), cacheKey, parsedData, 24*time.Hour)
		if err != nil {
			return nil, err
		}

		return resp, nil
	} else if err != nil {
		return nil, err
	}

	var resp UserProfileResponse
	err = json.Unmarshal([]byte(cacheData), &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (s *service) UpdateProfile(ctx context.Context, userID uint, req *UpdateProfileRequest, file *multipart.FileHeader) error {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if user.Employee == nil {
		return errors.New("employee data not found")
	}

	user, err = s.buildEmployeeData(ctx, user, req, file)
	if err != nil {
		return err
	}

	err = s.repo.UpdateEmployee(ctx, user.Employee)
	if err != nil {
		return err
	}

	err = s.cache.Del(ctx, fmt.Sprintf(constants.USER_CACHE_KEY, userID))
	if err != nil {
		return err
	}

	return nil
}

func (s *service) ChangePassword(ctx context.Context, userID uint, req *ChangePasswordRequest) error {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !s.bcrypt.CheckPasswordHash(req.OldPassword, user.PasswordHash) {
		return errors.New("invalid old password")
	}

	hashedPassword, err := s.bcrypt.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = hashedPassword
	user.MustChangePassword = false

	err = s.repo.UpdateUser(ctx, user)
	if err != nil {
		return err
	}

	err = s.cache.Del(ctx, fmt.Sprintf(constants.USER_CACHE_KEY, userID))
	if err != nil {
		return err
	}

	return nil
}

func (s *service) GetAllEmployees(ctx context.Context, page, limit int, search string) ([]EmployeeListResponse, *response.Meta, error) {
	users, total, err := s.repo.FindAllEmployees(ctx, page, limit, search)
	if err != nil {
		return nil, nil, err
	}

	if len(users) == 0 {
		return []EmployeeListResponse{}, nil, nil
	}

	var list []EmployeeListResponse
	for _, u := range users {
		deptName := "-"
		shiftName := "-"
		baseSalary := 0.0
		var deptID uint
		var shiftID uint

		if u.Employee != nil {
			if u.Employee.Department != nil {
				deptName = u.Employee.Department.Name
				deptID = u.Employee.DepartmentID
			}
			if u.Employee.Shift != nil {
				shiftName = u.Employee.Shift.Name
				shiftID = u.Employee.ShiftID
			}
			if u.Employee.BaseSalary != 0 {
				baseSalary = u.Employee.BaseSalary
			}

			list = append(list, EmployeeListResponse{
				ID:              u.Employee.ID,
				FullName:        u.Employee.FullName,
				NIK:             u.Employee.NIK,
				Username:        u.Username,
				DepartmentID:    deptID,
				DepartmentName:  deptName,
				ShiftID:         shiftID,
				ShiftName:       shiftName,
				RoleID:          u.Role.ID,
				BaseSalary:      baseSalary,
				Email:           u.Employee.Email,
				Position:        u.Employee.Position,
				MaritalStatus:   string(u.Employee.MaritalStatus),
				DependentsCount: u.Employee.DependentsCount,
				JoinDate:        formatDate(u.Employee.JoinDate),
				LastWorkingDate: formatDate(u.Employee.LastWorkingDate),
			})
		}
	}

	meta := response.NewMetaOffset(page, limit, total)
	return list, meta, nil
}

func formatDate(date *time.Time) *string {
	if date == nil {
		return nil
	}
	formatted := date.Format(time.DateOnly)
	return &formatted
}

// parseEmploymentDate reads a YYYY-MM-DD date. An empty value means no date.
func parseEmploymentDate(field, value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	date, err := time.ParseInLocation(time.DateOnly, value, time.Local)
	if err != nil {
		return nil, fmt.Errorf("%w: %s must be a YYYY-MM-DD date", ErrInvalidEmploymentDate, field)
	}
	return &date, nil
}

// checkPlacement rejects a role, department or shift of another company. An ID of 0 is not checked.
func (s *service) checkPlacement(ctx context.Context, roleID, departmentID, shiftID uint) error {
	if roleID > 0 {
		if _, err := s.repo.FindRoleByID(ctx, roleID); err != nil {
			return ErrRoleNotFound
		}
	}
	if departmentID > 0 {
		if found, err := s.repo.DepartmentExists(ctx, departmentID); err != nil {
			return err
		} else if !found {
			return ErrDepartmentNotFound
		}
	}
	if shiftID > 0 {
		if found, err := s.repo.ShiftExists(ctx, shiftID); err != nil {
			return err
		} else if !found {
			return ErrShiftNotFound
		}
	}
	return nil
}

func (s *service) CreateEmployee(ctx context.Context, req *CreateEmployeeRequest) (*CreateEmployeeResponse, error) {
	if s.subscription != nil {
		allowed, err := s.subscription.CheckEmployeeLimit(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to check employee limit: %w", err)
		}
		if !allowed {
			return nil, errors.New("employee limit reached for your subscription plan. please upgrade to add more employees")
		}
	}

	joinDate, err := parseEmploymentDate("join_date", req.JoinDate)
	if err != nil {
		return nil, err
	}

	if err := s.checkPlacement(ctx, req.RoleID, req.DepartmentID, req.ShiftID); err != nil {
		return nil, err
	}

	var generatedUsername string

	err = s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		generatedUsername = utils.GenerateUsername(req.FullName)

		plainPassword := config.GenerateRandomPassword(12)
		hashPass, err := s.bcrypt.HashPassword(plainPassword)
		if err != nil {
			return err
		}

		newUser := User{
			Username:           generatedUsername,
			PasswordHash:       hashPass,
			RoleID:             req.RoleID,
			CompanyID:          utils.GetCompanyIDFromCtx(ctx),
			MustChangePassword: true,
		}

		if err := s.repo.CreateUser(ctx, &newUser); err != nil {
			return err
		}

		newEmp := Employee{
			UserID:       newUser.ID,
			CompanyID:    utils.GetCompanyIDFromCtx(ctx),
			FullName:     req.FullName,
			NIK:          req.NIK,
			DepartmentID: req.DepartmentID,
			ShiftID:      req.ShiftID,
			BaseSalary:   req.BaseSalary,
			Email:        req.Email,
			Position:     req.Position,
			JoinDate:     joinDate,
		}

		if req.MaritalStatus != "" {
			newEmp.MaritalStatus = constants.MaritalStatus(req.MaritalStatus)
		}
		if req.DependentsCount != nil {
			newEmp.DependentsCount = *req.DependentsCount
		}

		if err := s.repo.CreateEmployee(ctx, &newEmp); err != nil {
			return err
		}

		if req.Email != "" {
			go func() {
				subject := "Basekarya - Akun Karyawan Baru"
				htmlBody := fmt.Sprintf(`
					<h2>Selamat datang di Basekarya!</h2>
					<p>Halo <strong>%s</strong>,</p>
					<p>Akun karyawan Anda telah dibuat. Berikut kredensial login Anda:</p>
					<table style="border-collapse: collapse; margin: 16px 0;">
						<tr><td style="padding: 8px 16px; border: 1px solid #ddd; background: #f9f9f9; font-weight: bold;">Username</td><td style="padding: 8px 16px; border: 1px solid #ddd;">%s</td></tr>
						<tr><td style="padding: 8px 16px; border: 1px solid #ddd; background: #f9f9f9; font-weight: bold;">Password</td><td style="padding: 8px 16px; border: 1px solid #ddd;">%s</td></tr>
					</table>
					<p style="color: #e74c3c; font-weight: bold;">Penting: Segera ubah password Anda setelah login pertama.</p>
					<br>
					<p>Terima kasih,</p>
					<p><strong>HR Team</strong></p>
				`, req.FullName, generatedUsername, plainPassword)
				_ = s.email.Send(req.Email, subject, htmlBody)
			}()
		}

		return s.leaveGenerator.GenerateInitialBalance(ctx, newEmp.ID)
	})

	if err != nil {
		return nil, err
	}

	return &CreateEmployeeResponse{Username: generatedUsername}, nil
}

func (s *service) UpdateEmployee(ctx context.Context, id uint, req *UpdateEmployeeRequest) error {
	emp, err := s.repo.FindEmployeeByID(ctx, id)
	if err != nil {
		return errors.New("employee not found")
	}

	if err := s.checkPlacement(ctx, req.RoleID, req.DepartmentID, req.ShiftID); err != nil {
		return err
	}

	if req.FullName != "" {
		emp.FullName = req.FullName
	}
	if req.NIK != "" {
		emp.NIK = req.NIK
	}
	if req.DepartmentID > 0 {
		emp.DepartmentID = req.DepartmentID
	}
	if req.ShiftID > 0 {
		emp.ShiftID = req.ShiftID
	}
	if req.BaseSalary > 0 {
		emp.BaseSalary = req.BaseSalary
	}
	if req.Email != "" {
		emp.Email = req.Email
	}
	if req.Position != "" {
		emp.Position = req.Position
	}
	if req.MaritalStatus != nil {
		emp.MaritalStatus = constants.MaritalStatus(*req.MaritalStatus)
	}
	if req.DependentsCount != nil {
		emp.DependentsCount = *req.DependentsCount
	}
	if req.JoinDate != nil {
		if emp.JoinDate, err = parseEmploymentDate("join_date", *req.JoinDate); err != nil {
			return err
		}
	}
	if req.LastWorkingDate != nil {
		if emp.LastWorkingDate, err = parseEmploymentDate("last_working_date", *req.LastWorkingDate); err != nil {
			return err
		}
	}
	if emp.JoinDate != nil && emp.LastWorkingDate != nil && emp.LastWorkingDate.Before(*emp.JoinDate) {
		return fmt.Errorf("%w: the last working date is before the join date", ErrInvalidEmploymentDate)
	}

	if err := s.repo.UpdateEmployee(ctx, emp); err != nil {
		return err
	}

	if req.RoleID > 0 && emp.User.ID > 0 {
		emp.User.RoleID = req.RoleID
		if err := s.repo.UpdateUser(ctx, &emp.User); err != nil {
			return err
		}
	}

	_ = s.cache.Del(ctx, fmt.Sprintf(constants.USER_CACHE_KEY, emp.UserID))

	return nil
}

func (s *service) DeleteEmployee(ctx context.Context, id uint) error {
	emp, err := s.repo.FindEmployeeByID(ctx, id)
	if err != nil {
		return errors.New("employee not found")
	}

	return s.repo.DeleteUser(ctx, emp.UserID)
}

func (s *service) buildEmployeeData(ctx context.Context, user *User, req *UpdateProfileRequest, file *multipart.FileHeader) (*User, error) {
	if req.FullName != "" {
		user.Employee.FullName = req.FullName
	}

	if req.PhoneNumber != "" {
		user.Employee.PhoneNumber = req.PhoneNumber
	}

	if req.BankName != "" {
		user.Employee.BankName = req.BankName
	}

	if req.BankAccountNumber != "" {
		user.Employee.BankAccountNumber = req.BankAccountNumber
	}

	if req.BankAccountHolder != "" {
		user.Employee.BankAccountHolder = req.BankAccountHolder
	}

	if req.NPWP != "" {
		user.Employee.NPWP = req.NPWP
	}

	if req.Email != "" {
		user.Employee.Email = req.Email
	}

	if req.MaritalStatus != "" {
		user.Employee.MaritalStatus = constants.MaritalStatus(req.MaritalStatus)
	}
	if req.DependentsCount != nil {
		user.Employee.DependentsCount = *req.DependentsCount
	}

	if file != nil {
		fileName := fmt.Sprintf("users/%d/profile-%d.jpg", user.ID, time.Now().Unix())
		fileURL, err := s.storage.UploadFileMultipart(ctx, file, fileName)
		if err != nil {
			return nil, err
		}

		user.Employee.ProfilePictureUrl = fileURL
	}

	return user, nil
}

func (s *service) FindApprovalUsers(ctx context.Context, permissionApprovalName string) ([]uint, error) {
	return s.repo.FindApprovalUsers(ctx, permissionApprovalName)
}
