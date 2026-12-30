package auth

import (
	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/apperror"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestLogin_Success(t *testing.T) {
	svc, userProv, hasher, tokenProv, _, _, _, _, _ := newTestAuthService()
	ctx := context.Background()

	userProv.On("FindByUsername", ctx, "admin").Return(&user.User{
		ID: 1, Username: "admin", PasswordHash: "hashed", Role: &rbac.Role{Name: "SUPERADMIN"}, IsPlatformAdmin: true, IsActive: true,
	}, nil)
	hasher.On("CheckPasswordHash", "pass123", "hashed").Return(true)
	tokenProv.On("GenerateToken", uint(1), uint(0), true, "SUPERADMIN", (*uint)(nil), []string(nil)).Return("jwt-token", nil)

	resp, err := svc.Login(ctx, "admin", "pass123")

	require.NoError(t, err)
	assert.Equal(t, "jwt-token", resp.Token)
	assert.False(t, resp.MustChangePassword)
}

func TestLogin_UserNotFound(t *testing.T) {
	svc, userProv, _, _, _, _, _, _, _ := newTestAuthService()
	ctx := context.Background()

	userProv.On("FindByUsername", ctx, "unknown").Return(nil, gorm.ErrRecordNotFound)

	resp, err := svc.Login(ctx, "unknown", "any")

	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, "Username atau password salah", err.Error())
}

func TestLogin_DatabaseFailureIsNotAWrongPassword(t *testing.T) {
	svc, userProv, _, _, _, _, _, _, _ := newTestAuthService()
	ctx := context.Background()

	dbErr := errors.New("connection refused")
	userProv.On("FindByUsername", ctx, "admin").Return(nil, dbErr)

	_, err := svc.Login(ctx, "admin", "pass123")

	require.ErrorIs(t, err, dbErr)
	assert.Nil(t, apperror.From(err))
}

func TestLogin_WrongPassword(t *testing.T) {
	svc, userProv, hasher, _, _, _, _, _, _ := newTestAuthService()
	ctx := context.Background()

	userProv.On("FindByUsername", ctx, "admin").Return(&user.User{
		ID: 1, Username: "admin", PasswordHash: "hashed", Role: &rbac.Role{Name: "SUPERADMIN"},
	}, nil)
	hasher.On("CheckPasswordHash", "wrong", "hashed").Return(false)

	resp, err := svc.Login(ctx, "admin", "wrong")

	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, "Username atau password salah", err.Error())
}

func TestLogin_InactiveAccount(t *testing.T) {
	account := &user.User{ID: 1, Username: "siti", PasswordHash: "hashed", Role: &rbac.Role{Name: "EMPLOYEE"}}
	tests := []struct {
		name          string
		passwordValid bool
		wantErr       string
	}{
		{"right password", true, ErrAccountInactive.Error()},
		{"wrong password does not reveal it", false, "Username atau password salah"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, userProv, hasher, tokenProv, _, _, _, _, _ := newTestAuthService()
			userProv.On("FindByUsername", mock.Anything, "siti").Return(account, nil)
			hasher.On("CheckPasswordHash", "pass", "hashed").Return(tt.passwordValid)
			tokenProv.On("GenerateToken", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return("token", nil)

			resp, err := svc.Login(context.Background(), "siti", "pass")

			require.EqualError(t, err, tt.wantErr)
			assert.Nil(t, resp)
		})
	}
}

func registerRequest() *RegisterCompanyRequest {
	return &RegisterCompanyRequest{
		CompanyName: "PT Maju", AdminName: "Siti Aminah", AdminEmail: "Siti@Example.com",
		Password: "secret123", PhoneNumber: "0812", PlanSlug: "free",
	}
}

func TestRegisterCompany_StoresTheAdminEmail(t *testing.T) {
	svc, users, hasher, _, _, _, companies, roles, masters := newTestAuthService()
	users.On("FindByUsername", mock.Anything, mock.Anything).Return(nil, gorm.ErrRecordNotFound).Maybe()
	users.On("FindByEmail", mock.Anything, "siti@example.com").Return(nil, gorm.ErrRecordNotFound)
	companies.On("FindPlanIDBySlug", mock.Anything, "free").Return(uint(1), nil)
	companies.On("CreateCompany", mock.Anything, mock.Anything).Return(nil).
		Run(func(args mock.Arguments) { args.Get(1).(*company.Company).ID = 3 })
	masters.On("SeedDefaults", mock.Anything, uint(3)).Return(nil)
	roles.On("Create", mock.Anything, mock.Anything).Return(nil)
	roles.On("FindPermissionIDsByGroupNames", mock.Anything, mock.Anything).Return([]uint{1}, nil)
	roles.On("AssignPermissions", mock.Anything, mock.Anything, mock.Anything, uint(3)).Return(nil)
	hasher.On("HashPassword", "secret123").Return("hash", nil)
	var admin *user.User
	users.On("CreateUser", mock.Anything, mock.Anything).Return(nil).
		Run(func(args mock.Arguments) { admin = args.Get(1).(*user.User) })

	_, err := svc.RegisterCompany(context.Background(), registerRequest())

	require.NoError(t, err)
	require.NotNil(t, admin.Email)
	assert.Equal(t, "siti@example.com", *admin.Email)
}

func TestRegisterCompany_EmailCheck(t *testing.T) {
	tests := map[string]struct {
		found   *user.User
		err     error
		wantErr string
	}{
		"registered":   {&user.User{ID: 1}, nil, "Email sudah terdaftar"},
		"lookup fails": {nil, errors.New("db down"), "failed to check email: db down"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			svc, users, _, _, _, _, companies, _, _ := newTestAuthService()
			users.On("FindByUsername", mock.Anything, mock.Anything).Return(nil, gorm.ErrRecordNotFound).Maybe()
			companies.On("FindPlanIDBySlug", mock.Anything, mock.Anything).Return(uint(0), nil).Maybe()
			if tt.found == nil {
				users.On("FindByEmail", mock.Anything, "siti@example.com").Return(nil, tt.err)
			} else {
				users.On("FindByEmail", mock.Anything, "siti@example.com").Return(tt.found, nil)
			}

			_, err := svc.RegisterCompany(context.Background(), registerRequest())

			require.EqualError(t, err, tt.wantErr)
			companies.AssertNotCalled(t, "CreateCompany", mock.Anything, mock.Anything)
		})
	}
}
