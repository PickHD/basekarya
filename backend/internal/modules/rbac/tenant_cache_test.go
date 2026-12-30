package rbac

import (
	"testing"

	"basekarya-backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTenantCacheService(t *testing.T) (Service, *testutil.TestDB) {
	t.Helper()
	tdb := setupRBACTestDB(t)
	seedRBACTestData(t, tdb)
	require.NoError(t, tdb.DB.Create(&Role{ID: 2, Name: "SUPERADMIN_B", CompanyID: 2}).Error)

	svc := NewService(NewRepository(tdb.DB), testutil.NewTestRedis(t), nil, testutil.NewTestTransactionManager(tdb.DB))
	return svc, tdb
}

func TestService_GetAllRoles_CacheIsTenantScoped(t *testing.T) {
	svc, _ := newTenantCacheService(t)

	roles, err := svc.GetAllRoles(testutil.CtxWithTenant(1, 1, false))
	require.NoError(t, err)
	assert.Equal(t, []RoleResponse{{ID: 1, Name: "SUPERADMIN"}}, roles)

	roles, err = svc.GetAllRoles(testutil.CtxWithTenant(2, 2, false))
	require.NoError(t, err)
	assert.Equal(t, []RoleResponse{{ID: 2, Name: "SUPERADMIN_B"}}, roles)
}

func TestService_GetRolePermissions_CachedRoleStaysHiddenFromOtherTenant(t *testing.T) {
	svc, _ := newTenantCacheService(t)

	_, err := svc.GetRolePermissions(testutil.CtxWithTenant(1, 1, false), 1)
	require.NoError(t, err)

	_, err = svc.GetRolePermissions(testutil.CtxWithTenant(2, 2, false), 1)
	assert.EqualError(t, err, "Role tidak ditemukan")
}

func TestService_AssignPermissions_ByPlatformAdminRefreshesOwningTenant(t *testing.T) {
	svc, _ := newTenantCacheService(t)
	tenant := testutil.CtxWithTenant(1, 1, false)
	admin := testutil.CtxWithTenant(0, 99, true)

	before, err := svc.GetRolePermissions(tenant, 1)
	require.NoError(t, err)
	require.Len(t, before.Permissions, 1)
	_, err = svc.GetRolePermissions(admin, 1)
	require.NoError(t, err)

	require.NoError(t, svc.AssignPermissions(admin, 1, &AssignPermissionsRequest{PermissionIDs: []uint{1, 2}}))

	after, err := svc.GetRolePermissions(tenant, 1)
	require.NoError(t, err)
	assert.Len(t, after.Permissions, 2)

	after, err = svc.GetRolePermissions(admin, 1)
	require.NoError(t, err)
	assert.Len(t, after.Permissions, 2)
}
