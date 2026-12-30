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

const (
	basicPlan uint = 2
	proPlan   uint = 3
)

// approvalDB seeds company 1 on the Basic plan with a pending request for Pro.
func approvalDB(t *testing.T) *testutil.TestDB {
	t.Helper()

	tdb := testutil.NewTestDB(
		&rbac.PermissionGroup{}, &rbac.Permission{}, &rbac.Role{}, &rbac.RolePermission{},
		&company.Company{}, &SubscriptionPlan{}, &SubscriptionRequest{},
	)
	t.Cleanup(tdb.Close)

	planID := basicPlan
	for _, row := range []any{
		&rbac.PermissionGroup{ID: 1, Name: "Payroll"},
		&rbac.Permission{ID: 1, Name: "VIEW_PAYROLL", DisplayName: "View Payroll", PermissionGroupID: 1},
		&rbac.Role{ID: 1, Name: string(constants.UserRoleSuperAdmin), CompanyID: 1},
		&SubscriptionPlan{ID: basicPlan, Name: "Basic", Slug: "basic", PriceMonthly: 99000},
		&SubscriptionPlan{ID: proPlan, Name: "Pro", Slug: "pro", PriceMonthly: 249000},
		&company.Company{ID: 1, Name: "TestCo", SubscriptionPlanID: &planID, SubscriptionStatus: constants.SubStatusExpired},
		&SubscriptionRequest{ID: 1, CompanyID: 1, CurrentPlanID: basicPlan, RequestedPlanID: proPlan, Status: constants.SubReqStatusPending},
	} {
		require.NoError(t, tdb.DB.Create(row).Error)
	}
	return tdb
}

func TestService_ReviewRequest_RollsBackWhenAStepFails(t *testing.T) {
	tdb := approvalDB(t)
	user, cache, storage := new(mockUser), new(mockCache), new(mockStorage)
	user.On("ForceResetPasswordByCompanyID", mock.Anything, uint(1)).Return(errors.New("db error"))
	storage.On("UploadFileMultipart", mock.Anything, mock.Anything, mock.Anything).Return("http://example.com/proof.jpg", nil)
	cache.On("Del", mock.Anything, mock.Anything).Return(nil)
	svc := NewService(NewRepository(tdb.DB), company.NewRepository(tdb.DB), rbac.NewRepository(tdb.DB), user, cache, storage,
		testutil.NewTestTransactionManager(tdb.DB))

	err := svc.ReviewRequest(testutil.CtxWithTenant(0, 10, true), 1,
		&ReviewRequest{Status: constants.SubReqStatusApproved}, &multipart.FileHeader{Filename: "proof.jpg"})
	require.Error(t, err)

	var request SubscriptionRequest
	require.NoError(t, tdb.DB.First(&request, 1).Error)
	assert.Equal(t, constants.SubReqStatusPending, request.Status, "the request can be reviewed again")

	var comp company.Company
	require.NoError(t, tdb.DB.First(&comp, 1).Error)
	assert.Equal(t, basicPlan, *comp.SubscriptionPlanID)
	assert.Equal(t, constants.SubStatusExpired, comp.SubscriptionStatus)

	var permissions int64
	require.NoError(t, tdb.DB.Model(&rbac.RolePermission{}).Count(&permissions).Error)
	assert.Zero(t, permissions)

	cache.AssertNotCalled(t, "Del", mock.Anything, mock.Anything)
}

func TestRepository_UpdateRequest_OnlyReviewsPendingRequestOnce(t *testing.T) {
	tdb := approvalDB(t)
	repo := NewRepository(tdb.DB)
	ctx := testutil.CtxWithTenant(0, 10, true)

	// Two reviewers load the same pending request.
	first, err := repo.FindRequestByID(ctx, 1)
	require.NoError(t, err)
	second, err := repo.FindRequestByID(ctx, 1)
	require.NoError(t, err)

	first.Status, first.Notes = constants.SubReqStatusApproved, "first"
	require.NoError(t, repo.UpdateRequest(ctx, first))

	second.Status, second.Notes = constants.SubReqStatusRejected, "second"
	require.EqualError(t, repo.UpdateRequest(ctx, second), "Permintaan ini sudah diproses")

	stored, err := repo.FindRequestByID(ctx, 1)
	require.NoError(t, err)
	assert.Equal(t, constants.SubReqStatusApproved, stored.Status)
	assert.Equal(t, "first", stored.Notes)
}
