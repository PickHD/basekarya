package onboarding

import (
	"context"
	"testing"
	"time"

	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestService_CreateWorkflow_BackgroundWorkUsesTenant(t *testing.T) {
	svc, repo, _, userProv, emailProv, companyProv, _, _, _, _ := newTestOnboardingService()
	brandingCompanyID := make(chan uint, 1)
	notifiedCompanyID := make(chan uint, 1)

	repo.On("CreateWorkflow", mock.Anything, mock.Anything).Return(nil)
	repo.On("MarkWorkflowEmailSent", mock.Anything, mock.Anything).Return(nil)
	emailProv.On("Send", mock.Anything, mock.Anything, mock.Anything).Return(nil)
	companyProv.On("FindByID", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		brandingCompanyID <- args.Get(1).(uint)
	}).Return(&company.Company{Name: "Company"}, nil)
	userProv.On("FindApprovalUsers", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
		notifiedCompanyID <- utils.GetCompanyIDFromCtx(args.Get(0).(context.Context))
	}).Return([]uint{}, nil)

	require.NoError(t, svc.CreateWorkflow(testutil.CtxWithTenant(2, 1, false), &CreateWorkflowRequest{
		NewHireName: "Jane", NewHireEmail: "jane@example.com",
	}))

	for name, got := range map[string]chan uint{
		"welcome email branding": brandingCompanyID,
		"task notification":      notifiedCompanyID,
	} {
		select {
		case id := <-got:
			assert.Equal(t, uint(2), id, name)
		case <-time.After(time.Second):
			t.Errorf("%s never ran", name)
		}
	}
}
