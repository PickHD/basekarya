package auth

import (
	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/utils"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

// errWrongLogin does not say which of the two is wrong, because that would reveal the usernames.
var errWrongLogin = apperror.Unauthorized("Username atau password salah")

// ErrAccountInactive means the credentials are right, but the account may not be used.
var ErrAccountInactive = apperror.Forbidden("Akun Anda tidak aktif. Hubungi admin perusahaan.")

type Service interface {
	Login(ctx context.Context, username, password string) (*LoginResponse, error)
	RegisterCompany(ctx context.Context, req *RegisterCompanyRequest) (*RegisterCompanyResponse, error)
	SendOrResendOTP(ctx context.Context, req *SendOrResendOTPRequest) error
	VerifyOTP(ctx context.Context, req *VerifyOTPRequest) (*VerifyOTPResponse, error)
	ResetPassword(ctx context.Context, req *ResetPasswordRequest) error
}

type service struct {
	user    UserProvider
	hasher  Hasher
	token   TokenProvider
	cache   CacheProvider
	email   EmailProvider
	company CompanyProvider
	role    RoleProvider
	master  MasterProvider
}

func NewService(user UserProvider, hasher Hasher, token TokenProvider, cache CacheProvider, email EmailProvider, company CompanyProvider, role RoleProvider, master MasterProvider) Service {
	return &service{
		user:    user,
		hasher:  hasher,
		token:   token,
		cache:   cache,
		email:   email,
		company: company,
		role:    role,
		master:  master,
	}
}

func (s *service) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	foundUser, err := s.user.FindByUsername(ctx, username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errWrongLogin
	}
	if err != nil {
		return nil, fmt.Errorf("failed to find account: %w", err)
	}

	if !s.hasher.CheckPasswordHash(password, foundUser.PasswordHash) {
		return nil, errWrongLogin
	}

	if !foundUser.IsActive {
		return nil, ErrAccountInactive
	}

	var employeeID *uint
	if foundUser.Employee != nil && foundUser.Role != nil && foundUser.Role.Name != string(constants.UserRolePlatformAdmin) {
		employeeID = &foundUser.Employee.ID
	}

	var permissions []string
	if foundUser.Role != nil {
		for _, permission := range foundUser.Role.Permissions {
			permissions = append(permissions, permission.Name)
		}
	}

	tokenString, err := s.token.GenerateToken(foundUser.ID, foundUser.CompanyID, foundUser.IsPlatformAdmin, foundUser.Role.Name, employeeID, permissions)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		Token:              tokenString,
		MustChangePassword: foundUser.MustChangePassword,
	}, nil
}

func (s *service) RegisterCompany(ctx context.Context, req *RegisterCompanyRequest) (*RegisterCompanyResponse, error) {
	adminEmail := normalizeEmail(req.AdminEmail)
	_, err := s.user.FindByEmail(ctx, adminEmail)
	if err == nil {
		return nil, apperror.Conflict("Email sudah terdaftar")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}

	planID, err := s.company.FindPlanIDBySlug(ctx, req.PlanSlug)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to find plan: %w", err)
	}
	if planID == 0 {
		return nil, apperror.BadRequest("Paket langganan tidak tersedia")
	}

	subscriptionStatus := constants.SubStatusActive
	if req.PlanSlug != "free" {
		subscriptionStatus = constants.SubStatusPendingPayment
	}

	newCompany := &company.Company{
		Name:               req.CompanyName,
		PhoneNumber:        req.PhoneNumber,
		Email:              req.AdminEmail,
		SubscriptionPlanID: &planID,
		SubscriptionStatus: subscriptionStatus,
	}
	if err := s.company.CreateCompany(ctx, newCompany); err != nil {
		return nil, fmt.Errorf("failed to create company: %w", err)
	}

	if err := s.master.SeedDefaults(ctx, newCompany.ID); err != nil {
		return nil, fmt.Errorf("failed to seed master data: %w", err)
	}

	superadminRole := &rbac.Role{
		Name:      "SUPERADMIN",
		CompanyID: newCompany.ID,
	}
	if err := s.role.Create(ctx, superadminRole); err != nil {
		return nil, fmt.Errorf("failed to create superadmin role: %w", err)
	}

	employeeRole := &rbac.Role{
		Name:      "EMPLOYEE",
		CompanyID: newCompany.ID,
	}
	if err := s.role.Create(ctx, employeeRole); err != nil {
		return nil, fmt.Errorf("failed to create employee role: %w", err)
	}

	allowedGroups := buildAllowedGroups(req.PlanSlug)
	permissionIDs, err := s.role.FindPermissionIDsByGroupNames(ctx, allowedGroups)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}
	if err := s.role.AssignPermissions(ctx, superadminRole.ID, permissionIDs, newCompany.ID); err != nil {
		return nil, fmt.Errorf("failed to assign permissions: %w", err)
	}

	hashPass, err := s.hasher.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	newUser := &user.User{
		Username:           utils.GenerateUsername(req.AdminName),
		Email:              &adminEmail,
		PasswordHash:       hashPass,
		RoleID:             superadminRole.ID,
		CompanyID:          newCompany.ID,
		MustChangePassword: false,
		IsActive:           true,
	}
	if err := s.user.CreateUser(ctx, newUser); err != nil {
		return nil, fmt.Errorf("failed to create admin user: %w", err)
	}

	return &RegisterCompanyResponse{
		Username: newUser.Username,
	}, nil
}

func buildAllowedGroups(planSlug string) []string {
	groups := make([]string, len(constants.AlwaysAvailableGroups))
	copy(groups, constants.AlwaysAvailableGroups)

	planModules, ok := constants.PlanModules[planSlug]
	if !ok {
		return groups
	}

	for _, mod := range planModules {
		if modGroups, exists := constants.ModulePermissionGroups[mod]; exists {
			groups = append(groups, modGroups...)
		}
	}

	return groups
}
