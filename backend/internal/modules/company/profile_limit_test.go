package company

import (
	"testing"

	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_GetProfile_MaxEmployeesFollowSubscriptionStatus(t *testing.T) {
	tests := []struct {
		status string
		want   int
	}{
		{status: constants.SubStatusActive, want: 50},
		{status: constants.SubStatusPendingPayment, want: 5},
		{status: constants.SubStatusExpired, want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			tdb := setupCompanyTestDB(t)
			require.NoError(t, tdb.DB.Exec(`CREATE TABLE subscription_plans (id INTEGER PRIMARY KEY, name TEXT, slug TEXT, max_employees INTEGER, features TEXT)`).Error)
			require.NoError(t, tdb.DB.Exec(`INSERT INTO subscription_plans VALUES (1, 'Free', 'free', 5, '{}'), (2, 'Basic', 'basic', 50, '{}')`).Error)
			planID := uint(2)
			require.NoError(t, tdb.DB.Create(&Company{ID: 1, Name: "TestCo", SubscriptionPlanID: &planID, SubscriptionStatus: tt.status}).Error)
			svc := NewService(NewRepository(tdb.DB), testutil.NewTestRedis(t), nil)

			resp, err := svc.GetProfile(testutil.CtxWithTenant(1, 1, false))

			require.NoError(t, err)
			assert.Equal(t, tt.want, resp.MaxEmployees)
			assert.Equal(t, "Basic", resp.SubscriptionPlanName)
		})
	}
}
