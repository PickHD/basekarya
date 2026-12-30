package subscription

import (
	"errors"
	"mime/multipart"
	"testing"

	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type approvalFixture struct {
	svc     Service
	db      *testutil.TestDB
	repo    *mockRepo
	company *mockCompanyRepo
	user    *mockUser
	cache   *mockCache
}

// newApprovalFixture wires the service to the real rbac repository, so tests
// can assert on the permissions that are actually stored.
func newApprovalFixture(t *testing.T, currentPlanID uint, roles ...rbac.Role) *approvalFixture {
	t.Helper()

	tdb := testutil.NewTestDB(&rbac.PermissionGroup{}, &rbac.Permission{}, &rbac.Role{}, &rbac.RolePermission{})
	t.Cleanup(tdb.Close)
	require.NoError(t, tdb.DB.Create(&rbac.PermissionGroup{ID: 1, Name: "Payroll"}).Error)
	require.NoError(t, tdb.DB.Create(&[]rbac.Permission{
		{ID: 1, Name: "VIEW_PAYROLL", DisplayName: "View Payroll", PermissionGroupID: 1},
		{ID: 2, Name: "GENERATE_PAYROLL", DisplayName: "Generate Payroll", PermissionGroupID: 1},
	}).Error)
	require.NoError(t, tdb.DB.Create(&roles).Error)

	f := &approvalFixture{
		db: tdb, repo: new(mockRepo), company: new(mockCompanyRepo), user: new(mockUser), cache: new(mockCache),
	}
	storage := new(mockStorage)
	f.svc = NewService(f.repo, f.company, rbac.NewRepository(tdb.DB), f.user, f.cache, storage, testutil.NewTestTransactionManager(tdb.DB))

	f.repo.On("FindRequestByID", mock.Anything, uint(1)).Return(&SubscriptionRequest{
		ID: 1, CompanyID: 1, CurrentPlanID: currentPlanID, RequestedPlanID: 3, Status: constants.SubReqStatusPending,
	}, nil)
	f.repo.On("FindPlanByID", mock.Anything, uint(3)).Return(&SubscriptionPlan{ID: 3, Slug: "pro"}, nil)
	f.repo.On("UpdateRequest", mock.Anything, mock.Anything).Return(nil)
	f.company.On("FindByID", mock.Anything, uint(1)).Return(&company.Company{ID: 1, SubscriptionPlanID: &currentPlanID}, nil)
	f.company.On("Update", mock.Anything, mock.Anything).Return(nil)
	f.user.On("ForceResetPasswordByCompanyID", mock.Anything, uint(1)).Return(nil)
	f.cache.On("Del", mock.Anything, mock.Anything).Return(nil)
	storage.On("UploadFileMultipart", mock.Anything, mock.Anything, mock.Anything).Return("http://example.com/proof.jpg", nil)

	return f
}

func (f *approvalFixture) approve() error {
	return f.svc.ReviewRequest(
		testutil.CtxWithTenant(0, 10, true), 1,
		&ReviewRequest{Status: constants.SubReqStatusApproved}, &multipart.FileHeader{Filename: "proof.jpg"},
	)
}

func (f *approvalFixture) permissionIDs(t *testing.T, roleID uint) []uint {
	t.Helper()
	ids := []uint{}
	require.NoError(t, f.db.DB.Model(&rbac.RolePermission{}).Where("role_id = ?", roleID).
		Order("permission_id").Pluck("permission_id", &ids).Error)
	return ids
}

func TestService_ReviewRequest_GrantsPlanPermissionsToSuperadminOnly(t *testing.T) {
	f := newApprovalFixture(t, 2,
		rbac.Role{ID: 1, Name: "EMPLOYEE", CompanyID: 1},
		rbac.Role{ID: 2, Name: string(constants.UserRoleSuperAdmin), CompanyID: 1},
		rbac.Role{ID: 3, Name: "HR", CompanyID: 1},
	)
	require.NoError(t, f.db.DB.Create(&rbac.RolePermission{RoleID: 3, PermissionID: 1, CompanyID: 1}).Error)

	require.NoError(t, f.approve())

	assert.Equal(t, []uint{1, 2}, f.permissionIDs(t, 2), "SUPERADMIN gets the plan permissions")
	assert.Empty(t, f.permissionIDs(t, 1), "EMPLOYEE must not gain permissions")
	assert.Equal(t, []uint{1}, f.permissionIDs(t, 3), "custom roles keep what the tenant configured")
	f.cache.AssertCalled(t, "Del", mock.Anything, "role:permission:1:2")
}

func TestService_ReviewRequest_MissingSuperadminFailsBeforeAnyWrite(t *testing.T) {
	f := newApprovalFixture(t, 2, rbac.Role{ID: 1, Name: "EMPLOYEE", CompanyID: 1})

	require.Error(t, f.approve())

	f.repo.AssertNotCalled(t, "UpdateRequest", mock.Anything, mock.Anything)
	f.company.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
}

func TestService_ReviewRequest_RenewalDoesNotForcePasswordReset(t *testing.T) {
	f := newApprovalFixture(t, 3, rbac.Role{ID: 2, Name: string(constants.UserRoleSuperAdmin), CompanyID: 1})

	require.NoError(t, f.approve())

	f.user.AssertNotCalled(t, "ForceResetPasswordByCompanyID", mock.Anything, mock.Anything)
}

func TestService_RequestUpgrade_SamePlan(t *testing.T) {
	planID := uint(2)

	tests := []struct {
		status  string
		wantErr string
	}{
		{status: constants.SubStatusActive, wantErr: "Perusahaan Anda sudah memakai paket ini"},
		{status: constants.SubStatusPendingPayment},
		{status: constants.SubStatusExpired},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			svc, repo, companyRepo, _, _, _, _ := newTestSubscriptionService()
			plan := &SubscriptionPlan{ID: planID, Slug: "basic", PriceMonthly: 99000}
			repo.On("FindPlanBySlug", mock.Anything, "basic").Return(plan, nil)
			repo.On("FindPlanByID", mock.Anything, planID).Return(plan, nil)
			repo.On("FindPendingRequestByCompanyID", mock.Anything, uint(1)).Return(nil, errors.New("not found"))
			repo.On("CreateRequest", mock.Anything, mock.Anything).Return(nil)
			companyRepo.On("FindByID", mock.Anything, uint(1)).Return(&company.Company{
				ID: 1, SubscriptionPlanID: &planID, SubscriptionStatus: tt.status,
			}, nil)

			resp, err := svc.RequestUpgrade(testutil.CtxWithTenant(1, 1, false), &UpgradeRequest{PlanSlug: "basic"})

			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, planID, resp.RequestedPlanID)
		})
	}
}
