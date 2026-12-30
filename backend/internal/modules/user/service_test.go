package user

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"basekarya-backend/internal/modules/department"
	"basekarya-backend/internal/modules/master"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/internal/testutil"

	"github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestService_GetProfile(t *testing.T) {
	tests := []struct {
		name       string
		userID     uint
		setupMocks func(*mockRepo, *mockCache)
		wantErr    bool
		errMsg     string
	}{
		{
			name:   "cache hit",
			userID: 1,
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				cachedData, _ := json.Marshal(&UserProfileResponse{
					ID:       1,
					Username: "john.doe",
					Role:     "EMPLOYEE",
					FullName: "John Doe",
				})
				cache.On("Get", mock.Anything, "user:1").Return(string(cachedData), nil)
			},
			wantErr: false,
		},
		{
			name:   "cache miss - db lookup success",
			userID: 2,
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "user:2").Return("", redis.Nil)
				repo.On("FindByID", mock.Anything, uint(2)).Return(&User{
					ID:                 2,
					Username:           "jane.doe",
					MustChangePassword: false,
					Role:               &rbac.Role{Name: "EMPLOYEE"},
					Employee: &Employee{
						FullName: "Jane Doe",
						NIK:      "EMP002",
						Department: &department.Department{Name: "Engineering"},
						Shift:      &master.Shift{Name: "Day", StartTime: "09:00", EndTime: "17:00"},
					},
				}, nil)
				cache.On("Set", mock.Anything, "user:2", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "cache miss - db lookup error",
			userID: 99,
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "user:99").Return("", redis.Nil)
				repo.On("FindByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "record not found",
		},
		{
			name:   "cache miss - super admin no employee",
			userID: 1,
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "user:1").Return("", redis.Nil)
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:                 1,
					Username:           "admin",
					MustChangePassword: false,
					Role:               &rbac.Role{Name: "SUPERADMIN"},
					Employee:           nil,
				}, nil)
				cache.On("Set", mock.Anything, "user:1", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "cache error",
			userID: 1,
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "user:1").Return("", errors.New("redis down"))
			},
			wantErr: true,
			errMsg:  "redis down",
		},
		{
			name:   "cache miss - set cache error",
			userID: 1,
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				cache.On("Get", mock.Anything, "user:1").Return("", redis.Nil)
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:       1,
					Username: "john.doe",
					Role:     &rbac.Role{Name: "EMPLOYEE"},
					Employee: &Employee{FullName: "John Doe"},
				}, nil)
				cache.On("Set", mock.Anything, "user:1", mock.Anything, mock.Anything).Return(errors.New("set failed"))
			},
			wantErr: true,
			errMsg:  "set failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, cache, _, _, _, _ := newTestUserService()
			tt.setupMocks(repo, cache)

			resp, err := svc.GetProfile(tt.userID)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				require.NoError(t, err)
				require.NotNil(t, resp)
				assert.Equal(t, tt.userID, resp.ID)
			}
		})
	}
}

func TestService_UpdateProfile(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		userID     uint
		req        *UpdateProfileRequest
		setupMocks func(*mockRepo, *mockStorage, *mockCache)
		wantErr    bool
		errMsg     string
	}{
		{
			name:   "success",
			userID: 1,
			req: &UpdateProfileRequest{
				FullName:    "John Updated",
				PhoneNumber: "081234567890",
			},
			setupMocks: func(repo *mockRepo, storage *mockStorage, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID: 1,
					Employee: &Employee{
						FullName: "John Doe",
					},
				}, nil)
				repo.On("UpdateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				cache.On("Del", mock.Anything, "user:1").Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "error user not found",
			userID: 99,
			req:    &UpdateProfileRequest{FullName: "Test"},
			setupMocks: func(repo *mockRepo, storage *mockStorage, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "record not found",
		},
		{
			name:   "error no employee data",
			userID: 2,
			req:    &UpdateProfileRequest{FullName: "Test"},
			setupMocks: func(repo *mockRepo, storage *mockStorage, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(2)).Return(&User{
					ID:       2,
					Employee: nil,
				}, nil)
			},
			wantErr: true,
			errMsg:  "Data karyawan tidak ditemukan",
		},
		{
			name:   "error update employee fails",
			userID: 1,
			req:    &UpdateProfileRequest{FullName: "John Updated"},
			setupMocks: func(repo *mockRepo, storage *mockStorage, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:       1,
					Employee: &Employee{FullName: "John Doe"},
				}, nil)
				repo.On("UpdateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "db error",
		},
		{
			name:   "error cache delete fails",
			userID: 1,
			req:    &UpdateProfileRequest{FullName: "John Updated"},
			setupMocks: func(repo *mockRepo, storage *mockStorage, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:       1,
					Employee: &Employee{FullName: "John Doe"},
				}, nil)
				repo.On("UpdateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				cache.On("Del", mock.Anything, "user:1").Return(errors.New("cache error"))
			},
			wantErr: true,
			errMsg:  "cache error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, storage, cache, _, _, _, _ := newTestUserService()
			tt.setupMocks(repo, storage, cache)

			err := svc.UpdateProfile(ctx, tt.userID, tt.req, nil)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestService_ChangePassword(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		userID     uint
		req        *ChangePasswordRequest
		setupMocks func(*mockRepo, *mockHasher, *mockCache)
		wantErr    bool
		errMsg     string
	}{
		{
			name:   "success",
			userID: 1,
			req: &ChangePasswordRequest{
				OldPassword:     "oldpass",
				NewPassword:     "newpass",
				ConfirmPassword: "newpass",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:           1,
					PasswordHash: "oldhash",
				}, nil)
				hasher.On("CheckPasswordHash", "oldpass", "oldhash").Return(true)
				hasher.On("HashPassword", "newpass").Return("newhash", nil)
				repo.On("UpdateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
				cache.On("Del", mock.Anything, "user:1").Return(nil)
			},
			wantErr: false,
		},
		{
			name:   "error user not found",
			userID: 99,
			req: &ChangePasswordRequest{
				OldPassword: "oldpass", NewPassword: "newpass", ConfirmPassword: "newpass",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "record not found",
		},
		{
			name:   "error invalid old password",
			userID: 1,
			req: &ChangePasswordRequest{
				OldPassword: "wrongpass", NewPassword: "newpass", ConfirmPassword: "newpass",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:           1,
					PasswordHash: "oldhash",
				}, nil)
				hasher.On("CheckPasswordHash", "wrongpass", "oldhash").Return(false)
			},
			wantErr: true,
			errMsg:  "Password lama salah",
		},
		{
			name:   "error hash password fails",
			userID: 1,
			req: &ChangePasswordRequest{
				OldPassword: "oldpass", NewPassword: "newpass", ConfirmPassword: "newpass",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:           1,
					PasswordHash: "oldhash",
				}, nil)
				hasher.On("CheckPasswordHash", "oldpass", "oldhash").Return(true)
				hasher.On("HashPassword", "newpass").Return("", errors.New("hash error"))
			},
			wantErr: true,
			errMsg:  "hash error",
		},
		{
			name:   "error update user fails",
			userID: 1,
			req: &ChangePasswordRequest{
				OldPassword: "oldpass", NewPassword: "newpass", ConfirmPassword: "newpass",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, cache *mockCache) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&User{
					ID:           1,
					PasswordHash: "oldhash",
				}, nil)
				hasher.On("CheckPasswordHash", "oldpass", "oldhash").Return(true)
				hasher.On("HashPassword", "newpass").Return("newhash", nil)
				repo.On("UpdateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, hasher, _, cache, _, _, _, _ := newTestUserService()
			tt.setupMocks(repo, hasher, cache)

			err := svc.ChangePassword(ctx, tt.userID, tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestService_GetAllEmployees(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		page       int
		limit      int
		search     string
		setupMocks func(*mockRepo)
		wantLen    int
		wantErr    bool
	}{
		{
			name:   "success with data",
			page:   1,
			limit:  10,
			search: "",
			setupMocks: func(repo *mockRepo) {
				repo.On("FindAllEmployees", mock.Anything, 1, 10, "").Return([]User{
					{
						ID:       1,
						Username: "john.doe",
						Role:     &rbac.Role{ID: 1, Name: "EMPLOYEE"},
						Employee: &Employee{
							ID: 1, FullName: "John Doe", NIK: "EMP001",
							Department: &department.Department{Name: "Engineering"},
							Shift:      &master.Shift{Name: "Day"},
							BaseSalary: 5000000,
							Email:      "john@example.com",
							Position:   "Developer",
						},
					},
				}, int64(1), nil)
			},
			wantLen: 1,
			wantErr: false,
		},
		{
			name:   "success empty list",
			page:   1,
			limit:  10,
			search: "",
			setupMocks: func(repo *mockRepo) {
				repo.On("FindAllEmployees", mock.Anything, 1, 10, "").Return([]User{}, int64(0), nil)
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:   "error repo fails",
			page:   1,
			limit:  10,
			search: "",
			setupMocks: func(repo *mockRepo) {
				repo.On("FindAllEmployees", mock.Anything, 1, 10, "").Return([]User(nil), int64(0), errors.New("db error"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, _, _, _, _ := newTestUserService()
			tt.setupMocks(repo)

			list, meta, err := svc.GetAllEmployees(ctx, tt.page, tt.limit, tt.search)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, list, tt.wantLen)
				if tt.wantLen > 0 {
					assert.NotNil(t, meta)
				}
			}
		})
	}
}

func TestService_CreateEmployee(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		req        *CreateEmployeeRequest
		setupMocks func(*mockRepo, *mockHasher, *mockLeaveGen, *mockSubscription, *mockEmail)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "success",
			req: &CreateEmployeeRequest{
				FullName:     "Jane Doe",
				NIK:          "EMP002",
				DepartmentID: 1,
				ShiftID:      1,
				RoleID:       1,
				BaseSalary:   5000000,
				Email:        "jane@example.com",
				Position:     "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
				hasher.On("HashPassword", mock.AnythingOfType("string")).Return("hashedpass", nil)
				repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1, Name: "EMPLOYEE"}, nil)
				repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
				repo.On("CreateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(nil)
				email.On("Send", "jane@example.com", "Basekarya - Akun Karyawan Baru", mock.AnythingOfType("string")).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "success without email",
			req: &CreateEmployeeRequest{
				FullName:     "No Email",
				NIK:          "EMP003",
				DepartmentID: 1,
				ShiftID:      1,
				RoleID:       1,
				BaseSalary:   5000000,
				Email:        "",
				Position:     "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
				hasher.On("HashPassword", mock.AnythingOfType("string")).Return("hashedpass", nil)
				repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1, Name: "EMPLOYEE"}, nil)
				repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
				repo.On("CreateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error subscription limit reached",
			req: &CreateEmployeeRequest{
				FullName: "Jane Doe", NIK: "EMP002",
				DepartmentID: 1, ShiftID: 1, RoleID: 1,
				BaseSalary: 5000000, Email: "jane@example.com", Position: "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(false, nil)
			},
			wantErr: true,
			errMsg:  "Jumlah karyawan sudah mencapai batas paket Anda. Upgrade paket untuk menambah karyawan.",
		},
		{
			name: "error subscription check fails",
			req: &CreateEmployeeRequest{
				FullName: "Jane Doe", NIK: "EMP002",
				DepartmentID: 1, ShiftID: 1, RoleID: 1,
				BaseSalary: 5000000, Email: "jane@example.com", Position: "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(false, errors.New("subscription error"))
			},
			wantErr: true,
			errMsg:  "failed to check employee limit: subscription error",
		},
		{
			name: "error role not found",
			req: &CreateEmployeeRequest{
				FullName: "Jane Doe", NIK: "EMP002",
				DepartmentID: 1, ShiftID: 1, RoleID: 99,
				BaseSalary: 5000000, Email: "jane@example.com", Position: "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
				hasher.On("HashPassword", mock.AnythingOfType("string")).Return("hashedpass", nil)
				repo.On("FindRoleByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "Role tidak ditemukan",
		},
		{
			name: "error create user fails",
			req: &CreateEmployeeRequest{
				FullName: "Jane Doe", NIK: "EMP002",
				DepartmentID: 1, ShiftID: 1, RoleID: 1,
				BaseSalary: 5000000, Email: "jane@example.com", Position: "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
				hasher.On("HashPassword", mock.AnythingOfType("string")).Return("hashedpass", nil)
				repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1}, nil)
				repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "db error",
		},
		{
			name: "error create employee fails",
			req: &CreateEmployeeRequest{
				FullName: "Jane Doe", NIK: "EMP002",
				DepartmentID: 1, ShiftID: 1, RoleID: 1,
				BaseSalary: 5000000, Email: "jane@example.com", Position: "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
				hasher.On("HashPassword", mock.AnythingOfType("string")).Return("hashedpass", nil)
				repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1}, nil)
				repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
				repo.On("CreateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "db error",
		},
		{
			name: "error leave generation fails",
			req: &CreateEmployeeRequest{
				FullName: "Jane Doe", NIK: "EMP002",
				DepartmentID: 1, ShiftID: 1, RoleID: 1,
				BaseSalary: 5000000, Email: "jane@example.com", Position: "Designer",
			},
			setupMocks: func(repo *mockRepo, hasher *mockHasher, leaveGen *mockLeaveGen, sub *mockSubscription, email *mockEmail) {
				sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
				hasher.On("HashPassword", mock.AnythingOfType("string")).Return("hashedpass", nil)
				repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1}, nil)
				repo.On("CreateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
				repo.On("CreateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(errors.New("leave error"))
			},
			wantErr: true,
			errMsg:  "leave error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, hasher, _, _, leaveGen, _, sub, email := newTestUserService()
			tt.setupMocks(repo, hasher, leaveGen, sub, email)
			repo.On("DepartmentExists", mock.Anything, uint(1)).Return(true, nil)
			repo.On("ShiftExists", mock.Anything, uint(1)).Return(true, nil)

			resp, err := svc.CreateEmployee(ctx, tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
				assert.Nil(t, resp)
			} else {
				require.NoError(t, err)
				require.NotNil(t, resp)
				assert.NotEmpty(t, resp.Username)
			}
		})
	}
}

func TestService_UpdateEmployee(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		id         uint
		req        *UpdateEmployeeRequest
		setupMocks func(*mockRepo, *mockCache)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "success",
			id:   1,
			req: &UpdateEmployeeRequest{
				FullName: "John Updated",
				Position: "Senior Developer",
			},
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{
					ID: 1, FullName: "John Doe", Position: "Developer", UserID: 10,
				}, nil)
				repo.On("UpdateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				cache.On("Del", mock.Anything, "user:10").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "success with role update",
			id:   1,
			req: &UpdateEmployeeRequest{
				FullName: "John Updated",
				RoleID:   2,
			},
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{
					ID: 1, FullName: "John Doe", Position: "Developer", UserID: 10,
					User: User{ID: 10, RoleID: 1},
				}, nil)
				repo.On("FindRoleByID", mock.Anything, uint(2)).Return(&rbac.Role{ID: 2}, nil)
				repo.On("UpdateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(nil)
				repo.On("UpdateUser", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
				cache.On("Del", mock.Anything, "user:10").Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error employee not found",
			id:   99,
			req:  &UpdateEmployeeRequest{FullName: "Test"},
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				repo.On("FindEmployeeByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "Karyawan tidak ditemukan",
		},
		{
			name: "error update fails",
			id:   1,
			req:  &UpdateEmployeeRequest{FullName: "John Updated"},
			setupMocks: func(repo *mockRepo, cache *mockCache) {
				repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{
					ID: 1, FullName: "John Doe",
				}, nil)
				repo.On("UpdateEmployee", mock.Anything, mock.AnythingOfType("*user.Employee")).Return(errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, cache, _, _, _, _ := newTestUserService()
			tt.setupMocks(repo, cache)

			err := svc.UpdateEmployee(ctx, tt.id, tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestService_DeleteEmployee(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		id         uint
		setupMocks func(*mockRepo)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "success",
			id:   1,
			setupMocks: func(repo *mockRepo) {
				repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{
					ID: 1, UserID: 1,
				}, nil)
				repo.On("DeleteUser", mock.Anything, uint(1)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error employee not found",
			id:   99,
			setupMocks: func(repo *mockRepo) {
				repo.On("FindEmployeeByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "Karyawan tidak ditemukan",
		},
		{
			name: "error delete user fails",
			id:   1,
			setupMocks: func(repo *mockRepo) {
				repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{
					ID: 1, UserID: 1,
				}, nil)
				repo.On("DeleteUser", mock.Anything, uint(1)).Return(errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "db error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, _, _, _, _ := newTestUserService()
			tt.setupMocks(repo)

			err := svc.DeleteEmployee(ctx, tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, tt.errMsg, err.Error())
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestService_UpdateEmployee_LastWorkingDate(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)
	current := time.Date(2026, 8, 31, 0, 0, 0, 0, time.Local)
	text := func(v string) *string { return &v }
	tests := []struct {
		name string
		in   *string
		want string
	}{
		{"set", text("2026-09-15"), "2026-09-15"},
		{"left out keeps it", nil, "2026-08-31"},
		{"empty clears it", text(""), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, cache, _, _, _, _ := newTestUserService()
			emp := &Employee{ID: 1, UserID: 1, LastWorkingDate: &current}
			repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(emp, nil)
			repo.On("UpdateEmployee", mock.Anything, emp).Return(nil)
			cache.On("Del", mock.Anything, mock.Anything).Return(nil)

			require.NoError(t, svc.UpdateEmployee(ctx, 1, &UpdateEmployeeRequest{LastWorkingDate: tt.in}))

			got := ""
			if emp.LastWorkingDate != nil {
				got = emp.LastWorkingDate.Format(time.DateOnly)
			}
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("invalid", func(t *testing.T) {
		svc, repo, _, _, _, _, _, _, _ := newTestUserService()
		repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{ID: 1}, nil)

		err := svc.UpdateEmployee(ctx, 1, &UpdateEmployeeRequest{LastWorkingDate: text("15-09-2026")})

		require.ErrorIs(t, err, ErrInvalidEmploymentDate)
		repo.AssertNotCalled(t, "UpdateEmployee", mock.Anything, mock.Anything)
	})
}

func TestService_GetAllEmployees_LastWorkingDate(t *testing.T) {
	last := time.Date(2026, 8, 31, 0, 0, 0, 0, time.Local)
	svc, repo, _, _, _, _, _, _, _ := newTestUserService()
	repo.On("FindAllEmployees", mock.Anything, 1, 10, "").Return([]User{
		{ID: 1, Role: &rbac.Role{ID: 1}, Employee: &Employee{ID: 1, JoinDate: &last, LastWorkingDate: &last}},
		{ID: 2, Role: &rbac.Role{ID: 1}, Employee: &Employee{ID: 2}},
	}, int64(2), nil)

	list, _, err := svc.GetAllEmployees(testutil.CtxWithTenant(1, 1, false), 1, 10, "")

	require.NoError(t, err)
	require.NotNil(t, list[0].LastWorkingDate)
	assert.Equal(t, "2026-08-31", *list[0].LastWorkingDate)
	assert.Nil(t, list[1].LastWorkingDate)
	require.NotNil(t, list[0].JoinDate)
	assert.Equal(t, "2026-08-31", *list[0].JoinDate)
	assert.Nil(t, list[1].JoinDate)
}

func TestService_UpdateEmployee_JoinDate(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)
	date := func(day int) *time.Time {
		d := time.Date(2026, 8, day, 0, 0, 0, 0, time.Local)
		return &d
	}
	text := func(v string) *string { return &v }
	tests := []struct {
		name       string
		join, last *string
		want       string
		wantErr    string
	}{
		{name: "set", join: text("2026-08-05"), want: "2026-08-05"},
		{name: "left out keeps it", want: "2026-08-10"},
		{name: "empty clears it", join: text(""), want: ""},
		{name: "one working day", join: text("2026-08-20"), want: "2026-08-20"},
		{name: "not a date", join: text("05-08-2026"), wantErr: "Tanggal bergabung tidak valid"},
		{name: "after the last working date", join: text("2026-08-21"), wantErr: "tidak boleh sebelum"},
		{name: "last working date before the join date", last: text("2026-08-09"), wantErr: "tidak boleh sebelum"},
		{name: "both moved", join: text("2026-09-01"), last: text("2026-09-30"), want: "2026-09-01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, cache, _, _, _, _ := newTestUserService()
			emp := &Employee{ID: 1, UserID: 1, JoinDate: date(10), LastWorkingDate: date(20)}
			repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(emp, nil)
			repo.On("UpdateEmployee", mock.Anything, emp).Return(nil)
			cache.On("Del", mock.Anything, mock.Anything).Return(nil)

			err := svc.UpdateEmployee(ctx, 1, &UpdateEmployeeRequest{JoinDate: tt.join, LastWorkingDate: tt.last})

			if tt.wantErr != "" {
				require.ErrorIs(t, err, ErrInvalidEmploymentDate)
				assert.ErrorContains(t, err, tt.wantErr)
				repo.AssertNotCalled(t, "UpdateEmployee", mock.Anything, mock.Anything)
				return
			}
			require.NoError(t, err)
			got := ""
			if emp.JoinDate != nil {
				got = emp.JoinDate.Format(time.DateOnly)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestService_CreateEmployee_JoinDate(t *testing.T) {
	create := func(joinDate string) (*Employee, *mockRepo, error) {
		svc, repo, hasher, _, _, leaveGen, _, sub, _ := newTestUserService()
		var created *Employee
		sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
		hasher.On("HashPassword", mock.Anything).Return("hashed", nil)
		repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1}, nil)
		repo.On("CreateUser", mock.Anything, mock.Anything).Return(nil)
		repo.On("CreateEmployee", mock.Anything, mock.Anything).Return(nil).Run(func(args mock.Arguments) {
			created = args.Get(1).(*Employee)
		})
		leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(nil)
		_, err := svc.CreateEmployee(testutil.CtxWithTenant(1, 1, false), &CreateEmployeeRequest{FullName: "Siti", RoleID: 1, JoinDate: joinDate})
		return created, repo, err
	}

	emp, _, err := create("2026-11-16")
	require.NoError(t, err)
	require.NotNil(t, emp.JoinDate)
	assert.Equal(t, "2026-11-16", emp.JoinDate.Format(time.DateOnly))

	emp, _, err = create("")
	require.NoError(t, err)
	assert.Nil(t, emp.JoinDate)

	_, repo, err := create("16/11/2026")
	require.ErrorIs(t, err, ErrInvalidEmploymentDate)
	repo.AssertNotCalled(t, "CreateUser", mock.Anything, mock.Anything)
}

// A role of another company would hand its permissions to the employee.
func TestService_UpdateEmployee_UnknownRole(t *testing.T) {
	svc, repo, _, _, cache, _, _, _, _ := newTestUserService()
	repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{ID: 1, UserID: 10, User: User{ID: 10, RoleID: 1}}, nil)
	repo.On("FindRoleByID", mock.Anything, uint(99)).Return(nil, gorm.ErrRecordNotFound)
	repo.On("UpdateEmployee", mock.Anything, mock.Anything).Return(nil)
	repo.On("UpdateUser", mock.Anything, mock.Anything).Return(nil)
	cache.On("Del", mock.Anything, mock.Anything).Return(nil)

	err := svc.UpdateEmployee(testutil.CtxWithTenant(1, 1, false), 1, &UpdateEmployeeRequest{RoleID: 99})

	require.EqualError(t, err, "Role tidak ditemukan")
	repo.AssertNotCalled(t, "UpdateEmployee", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "UpdateUser", mock.Anything, mock.Anything)
}

func TestService_RejectsPlacementOutsideTheCompany(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)
	tests := []struct {
		name                       string
		roleErr                    error
		departmentFound, shiftFound bool
		departmentErr              error
		wantErr                    error
	}{
		{"role", gorm.ErrRecordNotFound, true, true, nil, ErrRoleNotFound},
		{"role lookup fails", errDatabase, true, true, nil, errDatabase},
		{"department", nil, false, true, nil, ErrDepartmentNotFound},
		{"shift", nil, true, false, nil, ErrShiftNotFound},
		{"lookup fails", nil, false, true, errDatabase, errDatabase},
	}
	for _, tt := range tests {
		setup := func() (Service, *mockRepo) {
			svc, repo, hasher, _, cache, leaveGen, _, sub, _ := newTestUserService()
			sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
			hasher.On("HashPassword", mock.Anything).Return("hashed", nil)
			leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(nil)
			cache.On("Del", mock.Anything, mock.Anything).Return(nil)
			repo.On("FindRoleByID", mock.Anything, uint(3)).Return(&rbac.Role{ID: 3}, tt.roleErr)
			repo.On("DepartmentExists", mock.Anything, uint(4)).Return(tt.departmentFound, tt.departmentErr)
			repo.On("ShiftExists", mock.Anything, uint(5)).Return(tt.shiftFound, nil)
			repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{ID: 1, UserID: 10, User: User{ID: 10}}, nil)
			for _, write := range []string{"CreateUser", "CreateEmployee", "UpdateEmployee", "UpdateUser"} {
				repo.On(write, mock.Anything, mock.Anything).Return(nil)
			}
			return svc, repo
		}

		t.Run("create with unknown "+tt.name, func(t *testing.T) {
			svc, repo := setup()

			_, err := svc.CreateEmployee(ctx, &CreateEmployeeRequest{FullName: "Siti", RoleID: 3, DepartmentID: 4, ShiftID: 5})

			require.ErrorIs(t, err, tt.wantErr)
			repo.AssertNotCalled(t, "CreateUser", mock.Anything, mock.Anything)
		})

		t.Run("update with unknown "+tt.name, func(t *testing.T) {
			svc, repo := setup()

			err := svc.UpdateEmployee(ctx, 1, &UpdateEmployeeRequest{RoleID: 3, DepartmentID: 4, ShiftID: 5})

			require.ErrorIs(t, err, tt.wantErr)
			repo.AssertNotCalled(t, "UpdateEmployee", mock.Anything, mock.Anything)
		})
	}
}

var errDatabase = errors.New("db error")

func TestService_CreateEmployee_SendsTheLoginDetails(t *testing.T) {
	svc, repo, hasher, _, _, leaveGen, _, sub, email := newTestUserService()
	sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
	repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1, Name: "EMPLOYEE"}, nil)
	repo.On("DepartmentExists", mock.Anything, uint(1)).Return(true, nil)
	repo.On("ShiftExists", mock.Anything, uint(1)).Return(true, nil)
	repo.On("CreateUser", mock.Anything, mock.Anything).Return(nil)
	repo.On("CreateEmployee", mock.Anything, mock.Anything).Return(nil)
	leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(nil)
	var password string
	hasher.On("HashPassword", mock.Anything).Return("hash", nil).Run(func(args mock.Arguments) { password = args.String(0) })
	bodies := make(chan string, 1)
	email.On("Send", "jane@example.com", "Basekarya - Akun Karyawan Baru", mock.Anything).Return(nil).
		Run(func(args mock.Arguments) { bodies <- args.String(2) })

	resp, err := svc.CreateEmployee(testutil.CtxWithTenant(1, 1, false), &CreateEmployeeRequest{
		FullName: "Jane <b>Doe</b>", NIK: "EMP002", DepartmentID: 1, ShiftID: 1, RoleID: 1, Email: "jane@example.com",
	})
	require.NoError(t, err)

	select {
	case body := <-bodies:
		assert.Contains(t, body, `<div class="header">`)
		assert.Contains(t, body, "Halo Jane &lt;b&gt;Doe&lt;/b&gt;,")
		assert.Contains(t, body, "<td>"+resp.Username+"</td>")
		assert.Contains(t, body, "<td>"+password+"</td>")
	case <-time.After(2 * time.Second):
		t.Fatal("no email was sent")
	}
}

func TestService_CreateEmployee_SendsNothingWhenRolledBack(t *testing.T) {
	svc, repo, hasher, _, _, leaveGen, _, sub, email := newTestUserService()
	sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
	repo.On("FindRoleByID", mock.Anything, uint(1)).Return(&rbac.Role{ID: 1, Name: "EMPLOYEE"}, nil)
	repo.On("DepartmentExists", mock.Anything, uint(1)).Return(true, nil)
	repo.On("ShiftExists", mock.Anything, uint(1)).Return(true, nil)
	repo.On("CreateUser", mock.Anything, mock.Anything).Return(nil)
	repo.On("CreateEmployee", mock.Anything, mock.Anything).Return(nil)
	hasher.On("HashPassword", mock.Anything).Return("hash", nil)
	leaveGen.On("GenerateInitialBalance", mock.Anything, mock.Anything).Return(errors.New("no leave types"))
	sent := make(chan struct{}, 1)
	email.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil).Run(func(mock.Arguments) { sent <- struct{}{} })

	_, err := svc.CreateEmployee(testutil.CtxWithTenant(1, 1, false), &CreateEmployeeRequest{
		FullName: "Jane Doe", NIK: "EMP002", DepartmentID: 1, ShiftID: 1, RoleID: 1, Email: "jane@example.com",
	})

	require.EqualError(t, err, "no leave types")
	select {
	case <-sent:
		t.Fatal("sent login details for an account that does not exist")
	case <-time.After(50 * time.Millisecond):
	}
}

func TestService_DuplicateNIK(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)
	duplicate := &mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'EMP001' for key 'employees.nik'"}
	svc, repo, hasher, _, _, _, _, sub, _ := newTestUserService()
	sub.On("CheckEmployeeLimit", mock.Anything).Return(true, nil)
	hasher.On("HashPassword", mock.Anything).Return("hash", nil)
	repo.On("CreateUser", mock.Anything, mock.Anything).Return(nil)
	repo.On("CreateEmployee", mock.Anything, mock.Anything).Return(duplicate)
	repo.On("FindEmployeeByID", mock.Anything, uint(1)).Return(&Employee{ID: 1}, nil)
	repo.On("UpdateEmployee", mock.Anything, mock.Anything).Return(duplicate)

	_, err := svc.CreateEmployee(ctx, &CreateEmployeeRequest{FullName: "Siti", NIK: "EMP001"})
	assert.EqualError(t, err, "NIK sudah dipakai karyawan lain")

	err = svc.UpdateEmployee(ctx, 1, &UpdateEmployeeRequest{NIK: "EMP001"})
	assert.EqualError(t, err, "NIK sudah dipakai karyawan lain")
}
