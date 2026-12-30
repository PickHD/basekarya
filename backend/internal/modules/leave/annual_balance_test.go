package leave

import (
	"context"
	"testing"
	"time"

	"basekarya-backend/internal/modules/master"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedSecondLeaveTenant(t *testing.T, db *testutil.TestDB) {
	t.Helper()

	require.NoError(t, db.DB.Create(&user.User{ID: 2, Username: "jane", RoleID: 1, CompanyID: 2}).Error)
	require.NoError(t, db.DB.Create(&user.Employee{
		ID: 2, UserID: 2, CompanyID: 2, DepartmentID: 1, ShiftID: 1,
		NIK: "EMP002", FullName: "Jane Doe",
	}).Error)
	require.NoError(t, db.DB.Create(&master.LeaveType{
		ID: 2, Name: "Annual (company 2)", DefaultQuota: 20, IsDeducted: true, CompanyID: 2,
	}).Error)
}

func newAnnualBalanceService(db *testutil.TestDB) Service {
	return NewService(NewRepository(db.DB), nil, nil, nil, testutil.NewTestTransactionManager(db.DB), nil)
}

func TestService_GenerateAnnualBalance_KeepsTenantsSeparate(t *testing.T) {
	tdb := setupLeaveTestDB(t)
	seedLeaveTestData(t, tdb)
	seedSecondLeaveTenant(t, tdb)
	svc := newAnnualBalanceService(tdb)

	// The scheduler runs without a tenant in the context.
	require.NoError(t, svc.GenerateAnnualBalance(context.Background()))

	var balances []LeaveBalance
	require.NoError(t, tdb.DB.Order("employee_id").Find(&balances).Error)
	require.Len(t, balances, 2, "each employee gets only the leave types of their own company")

	assert.Equal(t, uint(1), balances[0].EmployeeID)
	assert.Equal(t, uint(1), balances[0].LeaveTypeID)
	assert.Equal(t, uint(1), balances[0].CompanyID)
	assert.Equal(t, 12, balances[0].QuotaLeft)

	assert.Equal(t, uint(2), balances[1].EmployeeID)
	assert.Equal(t, uint(2), balances[1].LeaveTypeID)
	assert.Equal(t, uint(2), balances[1].CompanyID)
	assert.Equal(t, 20, balances[1].QuotaLeft)
}

func TestService_GenerateAnnualBalance_KeepsExistingBalance(t *testing.T) {
	tdb := setupLeaveTestDB(t)
	seedLeaveTestData(t, tdb)
	svc := newAnnualBalanceService(tdb)
	require.NoError(t, tdb.DB.Create(&LeaveBalance{
		EmployeeID: 1, LeaveTypeID: 1, CompanyID: 1, Year: time.Now().Year(),
		QuotaTotal: 12, QuotaUsed: 5, QuotaLeft: 7,
	}).Error)

	require.NoError(t, svc.GenerateAnnualBalance(context.Background()))

	var balances []LeaveBalance
	require.NoError(t, tdb.DB.Find(&balances).Error)
	require.Len(t, balances, 1)
	assert.Equal(t, 7, balances[0].QuotaLeft)
}
