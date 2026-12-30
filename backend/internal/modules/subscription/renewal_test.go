package subscription

import (
	"errors"
	"mime/multipart"
	"testing"
	"time"

	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/rbac"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestService_RequestUpgrade_RenewalWindow(t *testing.T) {
	inDays := func(days int) *time.Time {
		at := time.Now().AddDate(0, 0, days)
		return &at
	}

	tests := []struct {
		name      string
		expiresAt *time.Time
		allowed   bool
	}{
		{name: "no expiry, such as the free plan", expiresAt: nil},
		{name: "8 days left", expiresAt: inDays(8)},
		{name: "7 days left", expiresAt: inDays(7), allowed: true},
		{name: "last day", expiresAt: inDays(0), allowed: true},
		{name: "lapsed but not yet marked as expired", expiresAt: inDays(-1), allowed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, companyRepo, _, _, _, _ := newTestSubscriptionService()
			planID := basicPlan
			repo.On("FindPlanBySlug", mock.Anything, "basic").Return(&SubscriptionPlan{ID: planID, Slug: "basic"}, nil)
			repo.On("FindPendingRequestByCompanyID", mock.Anything, uint(1)).Return(nil, errors.New("not found"))
			repo.On("CreateRequest", mock.Anything, mock.Anything).Return(nil)
			companyRepo.On("FindByID", mock.Anything, uint(1)).Return(&company.Company{
				ID: 1, SubscriptionPlanID: &planID,
				SubscriptionStatus: constants.SubStatusActive, SubscriptionExpiresAt: tt.expiresAt,
			}, nil)

			_, err := svc.RequestUpgrade(testutil.CtxWithTenant(1, 1, false), &UpgradeRequest{PlanSlug: "basic"})

			if tt.allowed {
				require.NoError(t, err)
			} else {
				require.EqualError(t, err, "Perusahaan Anda sudah memakai paket ini")
			}
		})
	}
}

func TestService_ReviewRequest_ExpiryDate(t *testing.T) {
	const period = 30 * 24 * time.Hour
	now := time.Now()
	soon, past := now.Add(5*24*time.Hour), now.Add(-5*24*time.Hour)

	tests := []struct {
		name          string
		requestedPlan uint
		expiresAt     *time.Time
		want          time.Time
	}{
		{name: "renewal keeps the remaining days", requestedPlan: basicPlan, expiresAt: &soon, want: soon.Add(period)},
		{name: "renewal after expiry starts today", requestedPlan: basicPlan, expiresAt: &past, want: now.Add(period)},
		{name: "first payment starts today", requestedPlan: basicPlan, expiresAt: nil, want: now.Add(period)},
		{name: "plan change starts today", requestedPlan: proPlan, expiresAt: &soon, want: now.Add(period)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tdb := approvalDB(t)
			require.NoError(t, tdb.DB.Model(&company.Company{}).Where("id = 1").Update("subscription_expires_at", tt.expiresAt).Error)
			require.NoError(t, tdb.DB.Model(&SubscriptionRequest{}).Where("id = 1").Update("requested_plan_id", tt.requestedPlan).Error)
			user, cache, storage := new(mockUser), new(mockCache), new(mockStorage)
			user.On("ForceResetPasswordByCompanyID", mock.Anything, uint(1)).Return(nil)
			storage.On("UploadFileMultipart", mock.Anything, mock.Anything, mock.Anything).Return("http://example.com/proof.jpg", nil)
			cache.On("Del", mock.Anything, mock.Anything).Return(nil)
			svc := NewService(NewRepository(tdb.DB), company.NewRepository(tdb.DB), rbac.NewRepository(tdb.DB), user, cache, storage,
				testutil.NewTestTransactionManager(tdb.DB))

			require.NoError(t, svc.ReviewRequest(testutil.CtxWithTenant(0, 10, true), 1,
				&ReviewRequest{Status: constants.SubReqStatusApproved}, &multipart.FileHeader{Filename: "proof.jpg"}))

			var comp company.Company
			require.NoError(t, tdb.DB.First(&comp, 1).Error)
			assert.Equal(t, constants.SubStatusActive, comp.SubscriptionStatus)
			require.NotNil(t, comp.SubscriptionExpiresAt)
			assert.WithinDuration(t, tt.want, *comp.SubscriptionExpiresAt, time.Minute)
		})
	}
}
