package department

import (
	"testing"

	"basekarya-backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func departmentNames(t *testing.T, items []LookupResponse) []string {
	t.Helper()
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Name)
	}
	return names
}

func TestService_GetAll_CacheIsTenantScoped(t *testing.T) {
	tdb := setupDeptTestDB(t)
	require.NoError(t, tdb.DB.Create(&[]Department{
		{ID: 1, Name: "Dept A", CompanyID: 1},
		{ID: 2, Name: "Dept B", CompanyID: 2},
	}).Error)
	svc := NewService(NewRepository(tdb.DB), testutil.NewTestRedis(t))

	tests := []struct {
		name            string
		companyID       uint
		isPlatformAdmin bool
		want            []string
	}{
		{name: "company 1", companyID: 1, want: []string{"Dept A"}},
		{name: "company 2 after company 1", companyID: 2, want: []string{"Dept B"}},
		{name: "platform admin", companyID: 1, isPlatformAdmin: true, want: []string{"Dept A", "Dept B"}},
		{name: "company 1 after platform admin", companyID: 1, want: []string{"Dept A"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.GetAll(testutil.CtxWithTenant(tt.companyID, 1, tt.isPlatformAdmin))
			require.NoError(t, err)
			assert.ElementsMatch(t, tt.want, departmentNames(t, got))
		})
	}
}

func TestService_Update_ByPlatformAdminRefreshesOwningTenant(t *testing.T) {
	tdb := setupDeptTestDB(t)
	require.NoError(t, tdb.DB.Create(&Department{ID: 1, Name: "Old", CompanyID: 1}).Error)
	svc := NewService(NewRepository(tdb.DB), testutil.NewTestRedis(t))
	tenant := testutil.CtxWithTenant(1, 1, false)
	admin := testutil.CtxWithTenant(0, 99, true)

	_, err := svc.GetAll(tenant)
	require.NoError(t, err)
	_, err = svc.GetAll(admin)
	require.NoError(t, err)

	_, err = svc.Update(admin, 1, &UpdateDepartmentRequest{Name: "New"})
	require.NoError(t, err)

	got, err := svc.GetAll(tenant)
	require.NoError(t, err)
	assert.Equal(t, []string{"New"}, departmentNames(t, got))

	got, err = svc.GetAll(admin)
	require.NoError(t, err)
	assert.Equal(t, []string{"New"}, departmentNames(t, got))
}
