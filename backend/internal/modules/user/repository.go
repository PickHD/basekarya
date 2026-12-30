package user

import (
	"basekarya-backend/internal/modules/department"
	"basekarya-backend/internal/modules/master"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/logger"
	"basekarya-backend/pkg/utils"
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	FindByUsername(ctx context.Context, username string) (*User, error)
	FindByID(ctx context.Context, id uint) (*User, error)
	UpdateEmployee(ctx context.Context, emp *Employee) error
	UpdateUser(ctx context.Context, user *User) error
	FindAllEmployees(ctx context.Context, page, limit int, search string) ([]User, int64, error)
	CreateUser(ctx context.Context, user *User) error
	CreateEmployee(ctx context.Context, emp *Employee) error
	DeleteUser(ctx context.Context, id uint) error
	IsUserActive(ctx context.Context, userID uint) (bool, error)
	FindEmployeeByID(ctx context.Context, id uint) (*Employee, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	UpdatePassword(ctx context.Context, userID uint, passwordHash string) error
	CountActiveEmployee(ctx context.Context) (int64, error)
	FindAllEmployeeActive(ctx context.Context) ([]Employee, error)
	FindApprovalUsers(ctx context.Context, permissionApprovalName string) ([]uint, error)
	FindRoleByID(ctx context.Context, id uint) (*rbac.Role, error)
	DepartmentExists(ctx context.Context, id uint) (bool, error)
	ShiftExists(ctx context.Context, id uint) (bool, error)
	FindAllUserIDs(ctx context.Context) ([]uint, error)
	ForceResetPasswordByCompanyID(ctx context.Context, companyID uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) FindByUsername(ctx context.Context, username string) (*User, error) {
	db := utils.GetDBFromContext(ctx, r.db)
	var user User

	err := db.Preload("Employee").Preload("Role.Permissions").Where("username = ?", username).First(&user).Error
	if err != nil {
		logger.Errorw("UserRepository.FindByUsername ERROR: ", err)

		return nil, err
	}

	return &user, nil
}

func (r *repository) FindByID(ctx context.Context, id uint) (*User, error) {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	var user User

	err := db.Preload("Employee.Department").Preload("Employee.Shift").Preload("Role").First(&user, id).Error
	if err != nil {
		logger.Errorw("UserRepository.FindByID ERROR: ", err)

		return nil, err
	}

	return &user, nil
}

func (r *repository) UpdateEmployee(ctx context.Context, emp *Employee) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	return db.Save(emp).Error
}

func (r *repository) UpdateUser(ctx context.Context, user *User) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	return db.Save(user).Error
}

func (r *repository) FindAllEmployees(ctx context.Context, page, limit int, search string) ([]User, int64, error) {
	db := utils.GetDBFromContext(ctx, r.db)
	var users []User
	var total int64

	query := utils.TenantScope(ctx, db.Model(&User{})).
		Joins("JOIN employees ON employees.user_id = users.id").
		Preload("Role").
		Preload("Employee").
		Preload("Employee.Department").
		Preload("Employee.Shift")

	// filter search by fullname or NIK/ID
	if search != "" {
		searchParam := "%" + search + "%"
		query = query.Where("LOWER(employees.full_name) LIKE LOWER(?) OR LOWER(employees.nik) LIKE LOWER(?)", searchParam, searchParam)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.Limit(limit).Offset(offset).Order("employees.full_name ASC").Find(&users).Error

	return users, total, err
}

func (r *repository) CreateUser(ctx context.Context, user *User) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	return db.Create(user).Error
}

func (r *repository) CreateEmployee(ctx context.Context, emp *Employee) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	return db.Create(emp).Error
}

func (r *repository) DeleteUser(ctx context.Context, id uint) error {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	return db.Delete(&User{}, id).Error
}

// IsUserActive is false for accounts that do not exist.
func (r *repository) IsUserActive(ctx context.Context, userID uint) (bool, error) {
	var count int64
	err := utils.GetDBFromContext(ctx, r.db).WithContext(ctx).Model(&User{}).
		Where("id = ? AND is_active = ?", userID, true).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) FindEmployeeByID(ctx context.Context, id uint) (*Employee, error) {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	var emp Employee
	err := db.Preload("User").First(&emp, id).Error
	return &emp, err
}

// FindByEmail looks at company admins first, because employees may be given any email.
func (r *repository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var users []User
	err := utils.GetDBFromContext(ctx, r.db).Preload("Employee").
		Joins("LEFT JOIN employees ON employees.user_id = users.id").
		Where("users.email = ? OR employees.email = ?", email, email).
		Order("users.email IS NULL, users.id").
		Limit(1).
		Find(&users).Error
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &users[0], nil
}

func (r *repository) UpdatePassword(ctx context.Context, userID uint, passwordHash string) error {
	return utils.GetDBFromContext(ctx, r.db).Model(&User{}).
		Where("id = ?", userID).
		Update("password_hash", passwordHash).Error
}

func (r *repository) CountActiveEmployee(ctx context.Context) (int64, error) {
	db := utils.GetDBFromContext(ctx, r.db)
	var totalActive int64
	if err := utils.TenantScope(ctx, db.Model(&User{})).
		Joins("JOIN roles on roles.id = users.role_id").
		Where("users.is_active = ? AND roles.name != ?", true, string(constants.UserRoleSuperAdmin)).
		Count(&totalActive).Error; err != nil {
		return 0, err
	}

	return totalActive, nil
}

func (r *repository) FindAllEmployeeActive(ctx context.Context) ([]Employee, error) {
	db := utils.GetDBFromContext(ctx, r.db)
	var employees []Employee

	if err := utils.TenantScope(ctx, db.Model(&Employee{})).
		Joins("User").
		Joins("JOIN roles on roles.id = User.role_id").
		Where("User.is_active = ? AND roles.name NOT IN ?", true, []string{string(constants.UserRolePlatformAdmin), string(constants.UserRoleSuperAdmin)}).
		Preload("User").
		Preload("User.Role").
		Preload("Department").
		Preload("Shift").
		Find(&employees).Error; err != nil {
		return nil, err
	}

	return employees, nil
}

func (r *repository) FindApprovalUsers(ctx context.Context, permissionApprovalName string) ([]uint, error) {
	db := utils.GetDBFromContext(ctx, r.db)
	var ids []uint
	err := utils.TenantScope(ctx, db.Model(&User{})).
		Joins("JOIN roles ON roles.id = users.role_id").
		Joins("JOIN role_permissions ON role_permissions.role_id = roles.id").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("permissions.name = ?", permissionApprovalName).
		Select("users.id").
		Scan(&ids).Error

	if err != nil {
		logger.Errorw("UserRepository.FindApprovalUsers ERROR: ", err)

		return nil, err
	}

	return ids, nil
}

func (r *repository) ForceResetPasswordByCompanyID(ctx context.Context, companyID uint) error {
	return utils.GetDBFromContext(ctx, r.db).
		Model(&User{}).
		Where("company_id = ?", companyID).
		Update("must_change_password", true).Error
}

func (r *repository) FindRoleByID(ctx context.Context, id uint) (*rbac.Role, error) {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	var role rbac.Role
	err := db.First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *repository) FindAllUserIDs(ctx context.Context) ([]uint, error) {
	db := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db))
	var ids []uint
	err := db.Model(&User{}).
		Select("id").
		Scan(&ids).Error
	if err != nil {
		logger.Errorw("UserRepository.FindAllUserIDs ERROR: ", err)
		return nil, err
	}
	return ids, nil
}

// DepartmentExists is false for departments of another company.
func (r *repository) DepartmentExists(ctx context.Context, id uint) (bool, error) {
	return r.exists(ctx, &department.Department{}, id)
}

// ShiftExists is false for shifts of another company.
func (r *repository) ShiftExists(ctx context.Context, id uint) (bool, error) {
	return r.exists(ctx, &master.Shift{}, id)
}

func (r *repository) exists(ctx context.Context, model any, id uint) (bool, error) {
	var count int64
	err := utils.TenantScope(ctx, utils.GetDBFromContext(ctx, r.db).Model(model)).
		Where("id = ?", id).
		Count(&count).Error
	return count > 0, err
}
