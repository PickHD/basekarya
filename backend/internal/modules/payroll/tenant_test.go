package payroll

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestService_GeneratePayslipPDF_UsesCompanyOfPayroll(t *testing.T) {
	t.Chdir("../../..") // fonts are loaded relative to the backend root

	svc, repo, _, _, _, comp, _, _, _, _, _ := newTestService()
	repo.On("FindByID", mock.Anything, uint(5)).Return(&Payroll{
		ID: 5, CompanyID: 2, PeriodDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Employee: &user.Employee{ID: 7, FullName: "Jane Doe", CompanyID: 2},
	}, nil)
	comp.On("FindByID", mock.Anything, mock.Anything).Return(&company.Company{Name: "Company"}, nil)

	_, _, err := svc.GeneratePayslipPDF(testutil.CtxWithTenant(2, 1, false), 5, 0)
	require.NoError(t, err)

	comp.AssertCalled(t, "FindByID", mock.Anything, uint(2))
	comp.AssertNumberOfCalls(t, "FindByID", 1)
}

func TestHandler_BlastPayslipEmail_KeepsTenantInBackground(t *testing.T) {
	svc := new(mockService)
	companyID := make(chan uint, 1)
	svc.On("BlastPayslipEmail", mock.Anything, uint(1)).Run(func(args mock.Arguments) {
		ctx := args.Get(0).(context.Context)
		companyID <- utils.GetCompanyIDFromCtx(ctx)
	}).Return(errors.New("stop here"))

	at := testutil.NewAPITest(t, http.MethodPost, "/api/payroll/:id/blast-email", nil)
	at.WithAuthContext(&infrastructure.MyClaims{UserID: 1, CompanyID: 2})
	at.WithPathParams(map[string]string{"id": "1"})
	_, err := at.Execute(NewHandler(svc).BlastPayslipEmail)
	require.NoError(t, err)

	select {
	case got := <-companyID:
		assert.Equal(t, uint(2), got)
	case <-time.After(time.Second):
		t.Fatal("email was never sent")
	}
}
