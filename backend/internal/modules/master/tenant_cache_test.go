package master

import (
	"testing"

	"basekarya-backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_LookupCachesAreTenantScoped(t *testing.T) {
	tdb := testutil.NewTestDB(&Shift{}, &LeaveType{})
	t.Cleanup(tdb.Close)
	require.NoError(t, tdb.DB.Create(&[]Shift{
		{ID: 1, Name: "Shift A", StartTime: "09:00", EndTime: "17:00", CompanyID: 1},
		{ID: 2, Name: "Shift B", StartTime: "08:00", EndTime: "16:00", CompanyID: 2},
	}).Error)
	require.NoError(t, tdb.DB.Create(&[]LeaveType{
		{ID: 1, Name: "Leave A", DefaultQuota: 12, CompanyID: 1},
		{ID: 2, Name: "Leave B", DefaultQuota: 20, CompanyID: 2},
	}).Error)
	svc := NewService(NewRepository(tdb.DB), testutil.NewTestRedis(t))

	for companyID, want := range map[uint]struct{ shift, leaveType string }{
		1: {"Shift A", "Leave A"},
		2: {"Shift B", "Leave B"},
	} {
		ctx := testutil.CtxWithTenant(companyID, 1, false)

		shifts, err := svc.GetAllShifts(ctx)
		require.NoError(t, err)
		require.Len(t, shifts, 1)
		assert.Equal(t, want.shift, shifts[0].Name)

		leaveTypes, err := svc.GetAllLeaveTypes(ctx)
		require.NoError(t, err)
		require.Len(t, leaveTypes, 1)
		assert.Equal(t, want.leaveType, leaveTypes[0].Name)
	}
}
