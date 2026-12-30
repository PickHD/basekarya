package payroll

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func draftPayroll(id uint, employee user.Employee, month time.Month) Payroll {
	return Payroll{
		ID: id, EmployeeID: employee.ID, Employee: &employee, Status: constants.PayrollStatusDraft,
		PeriodDate: time.Date(settlementYear, month, 1, 0, 0, 0, 0, time.Local),
	}
}

func settledIn(employeeID uint, month int) []TaxRecord {
	records := taxRecords(employeeID, month, month)
	records[0].IsTaxSettlement = true
	return records
}

func TestDeleteDraft(t *testing.T) {
	siti := settlementEmployee(1, "Siti")
	paid := draftPayroll(7, siti, time.November)
	paid.Status = constants.PayrollStatusPaid

	tests := []struct {
		name    string
		payroll Payroll
		records []TaxRecord
		message string
	}{
		{"draft", draftPayroll(7, siti, time.November), taxRecords(1, 1, 11), ""},
		{"the settlement itself", draftPayroll(7, siti, time.December), settledIn(1, 12), ""},
		{"another employee was settled", draftPayroll(7, siti, time.November), settledIn(2, 12), ""},
		{"paid", paid, taxRecords(1, 1, 11), "sudah dibayar"},
		{"settled in a later month", draftPayroll(7, siti, time.November), settledIn(1, 12), "bulan setelahnya"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newSettlementFixture(12, nil, tt.records, nil)
			f.repo.On("FindByID", mock.Anything, uint(7)).Return(&tt.payroll, nil)
			f.repo.On("DeleteDrafts", mock.Anything, []uint{7}).Return(int64(1), nil)

			err := f.svc.DeleteDraft(testutil.CtxWithTenant(1, 1, false), 7)

			if tt.message == "" {
				require.NoError(t, err)
				f.repo.AssertNumberOfCalls(t, "DeleteDrafts", 1)
				return
			}
			require.ErrorIs(t, err, ErrPayrollLocked)
			assert.ErrorContains(t, err, tt.message)
			f.repo.AssertNotCalled(t, "DeleteDrafts", mock.Anything, mock.Anything)
		})
	}

	t.Run("paid while deleting", func(t *testing.T) {
		payroll := draftPayroll(7, siti, time.November)
		f := newSettlementFixture(12, nil, nil, nil)
		f.repo.On("FindByID", mock.Anything, uint(7)).Return(&payroll, nil)
		f.repo.On("DeleteDrafts", mock.Anything, []uint{7}).Return(int64(0), nil)

		assert.ErrorIs(t, f.svc.DeleteDraft(testutil.CtxWithTenant(1, 1, false), 7), ErrPayrollLocked)
	})
}

func TestDeleteDrafts(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)
	drafts := []Payroll{
		draftPayroll(7, settlementEmployee(1, "Siti"), time.November),
		draftPayroll(8, settlementEmployee(2, "Budi"), time.November),
	}
	req := &DeleteDraftsRequest{Month: 11, Year: settlementYear}

	t.Run("keeps drafts before a settlement", func(t *testing.T) {
		f := newSettlementFixture(12, nil, settledIn(1, 12), nil)
		f.repo.On("FindDrafts", mock.Anything, 11, settlementYear).Return(drafts, nil)
		f.repo.On("DeleteDrafts", mock.Anything, []uint{8}).Return(int64(1), nil)

		resp, err := f.svc.DeleteDrafts(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, int64(1), resp.DeletedCount)
		require.Len(t, resp.Warnings, 1)
		assert.Contains(t, resp.Warnings[0], "Siti")
	})

	t.Run("nothing to delete", func(t *testing.T) {
		f := newSettlementFixture(12, nil, nil, nil)
		f.repo.On("FindDrafts", mock.Anything, 11, settlementYear).Return([]Payroll{}, nil)

		resp, err := f.svc.DeleteDrafts(ctx, req)

		require.NoError(t, err)
		assert.Equal(t, &DeleteDraftsResponse{Warnings: []string{}}, resp)
		f.repo.AssertNotCalled(t, "DeleteDrafts", mock.Anything, mock.Anything)
	})
}

func TestRepository_DeleteDrafts(t *testing.T) {
	db := setupPayrollTestDB(t)
	repo := NewRepository(db.DB)
	november := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.Local)
	create := func(id, companyID uint, period time.Time, status constants.PayrollStatus) {
		require.NoError(t, db.DB.Create(&Payroll{
			ID: id, CompanyID: companyID, EmployeeID: id, PeriodDate: period, Status: status,
		}).Error)
	}
	create(1, 1, november, constants.PayrollStatusDraft)
	create(2, 1, november, constants.PayrollStatusPaid)
	create(3, 1, november.AddDate(0, 1, 0), constants.PayrollStatusDraft)
	create(4, 2, november, constants.PayrollStatusDraft)
	ids := func(payrolls []Payroll) []uint {
		found := []uint{}
		for _, p := range payrolls {
			found = append(found, p.ID)
		}
		return found
	}
	ctx := testutil.CtxWithTenant(1, 1, false)

	drafts, err := repo.FindDrafts(ctx, 11, 2026)
	require.NoError(t, err)
	assert.Equal(t, []uint{1}, ids(drafts))

	// Platform admins are not limited to a company elsewhere, but a mass deletion must be.
	drafts, err = repo.FindDrafts(testutil.CtxWithTenant(0, 9, true), 11, 2026)
	require.NoError(t, err)
	assert.Empty(t, drafts)

	deleted, err := repo.DeleteDrafts(ctx, []uint{1, 2, 4})
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	var left []Payroll
	require.NoError(t, db.DB.Order("id").Find(&left).Error)
	assert.Equal(t, []uint{2, 3, 4}, ids(left))

	existing, err := repo.GetExistingEmployeeID(ctx, 11, 2026)
	require.NoError(t, err)
	assert.Equal(t, map[uint]bool{2: true}, existing, "the deleted payroll can be generated again")
}

// Loans are only settled when the status really changes, so a payroll that was deleted or
// paid in the meantime must fail.
func TestRepository_UpdateStatus_FailsWithoutChange(t *testing.T) {
	db := setupPayrollTestDB(t)
	repo := NewRepository(db.DB)
	ctx := testutil.CtxWithTenant(1, 1, false)
	for id, status := range map[uint]constants.PayrollStatus{1: constants.PayrollStatusDraft, 2: constants.PayrollStatusPaid} {
		require.NoError(t, db.DB.Create(&Payroll{ID: id, CompanyID: 1, EmployeeID: id, PeriodDate: time.Now(), Status: status}).Error)
	}
	require.NoError(t, db.DB.Delete(&Payroll{}, 1).Error)

	assert.Error(t, repo.UpdateStatus(ctx, 1, constants.PayrollStatusPaid), "deleted")
	assert.Error(t, repo.UpdateStatus(ctx, 2, constants.PayrollStatusPaid), "already paid")
}

func TestHandler_DeleteDraft(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{"deleted", nil, http.StatusOK, ""},
		{"locked", ErrPayrollLocked.With("sudah dibayar"), http.StatusUnprocessableEntity, "sudah dibayar"},
		{"missing", gorm.ErrRecordNotFound, http.StatusNotFound, "Payroll tidak ditemukan"},
		{"internal error", errors.New("db error"), http.StatusInternalServerError, "Terjadi gangguan di server"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			svc.On("DeleteDraft", mock.Anything, uint(7)).Return(tt.err)
			at := testutil.NewAPITest(t, http.MethodDelete, "/api/payrolls/7", nil).WithPathParams(map[string]string{"id": "7"})

			rec, err := at.Execute(NewHandler(svc).DeleteDraft)

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.wantMessage)
			svc.AssertExpectations(t)
		})
	}
}

func TestHandler_DeleteDrafts(t *testing.T) {
	tests := []struct {
		query      string
		wantStatus int
	}{
		{"?month=11&year=2026", http.StatusOK},
		{"?month=0&year=2026", http.StatusBadRequest},
		{"?month=11", http.StatusBadRequest},
		{"", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			svc := new(mockService)
			svc.On("DeleteDrafts", mock.Anything, &DeleteDraftsRequest{Month: 11, Year: 2026}).
				Return(&DeleteDraftsResponse{DeletedCount: 3, Warnings: []string{}}, nil)

			rec, err := testutil.NewAPITest(t, http.MethodDelete, "/api/payrolls"+tt.query, nil).Execute(NewHandler(svc).DeleteDrafts)

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.wantStatus == http.StatusOK {
				assert.Contains(t, rec.Body.String(), `"deleted_count":3`)
			}
		})
	}
}
