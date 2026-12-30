package payroll

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestHandler_DownloadPayslipPDF_LimitsToOwnPayslips(t *testing.T) {
	tests := []struct {
		name        string
		permissions []string
		wantOwner   uint
	}{
		{"download only", []string{constants.DOWNLOAD_PAYSLIP}, 5},
		{"payroll staff", []string{constants.DOWNLOAD_PAYSLIP, constants.VIEW_PAYROLL}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			svc.On("GeneratePayslipPDF", mock.Anything, uint(1), mock.Anything).Return(nil, nil, errors.New("stop here"))
			at := testutil.NewAPITest(t, http.MethodGet, "/:id", nil).
				WithPathParams(map[string]string{"id": "1"}).
				WithAuthContext(&infrastructure.MyClaims{UserID: 5, Permissions: tt.permissions})

			_, err := at.Execute(NewHandler(svc).DownloadPayslipPDF)

			require.NoError(t, err)
			svc.AssertCalled(t, "GeneratePayslipPDF", mock.Anything, uint(1), tt.wantOwner)
		})
	}
}

func TestService_GeneratePayslipPDF_ChecksTheOwner(t *testing.T) {
	t.Chdir("../../..") // fonts are loaded relative to the backend root
	tests := []struct {
		name     string
		employee *user.Employee
		ownerID  uint
		wantErr  error
	}{
		{"owner", &user.Employee{ID: 7, UserID: 5}, 5, nil},
		{"someone else", &user.Employee{ID: 7, UserID: 5}, 6, gorm.ErrRecordNotFound},
		{"deleted employee", nil, 6, gorm.ErrRecordNotFound},
		{"not limited", &user.Employee{ID: 7, UserID: 5}, 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, comp, _, _, _, _, _ := newTestService()
			repo.On("FindByID", mock.Anything, uint(1)).Return(&Payroll{
				ID: 1, CompanyID: 2, PeriodDate: time.Now(), Employee: tt.employee,
			}, nil)
			comp.On("FindByID", mock.Anything, uint(2)).Return(&company.Company{Name: "Company"}, nil)

			_, _, err := svc.GeneratePayslipPDF(testutil.CtxWithTenant(2, tt.ownerID, false), 1, tt.ownerID)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}
