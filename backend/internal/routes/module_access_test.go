package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"basekarya-backend/internal/bootstrap"
	"basekarya-backend/internal/middleware"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
)

// deniedModules refuses every module and records which one was asked for.
type deniedModules struct{ asked []string }

func (d *deniedModules) HasAccess(_ context.Context, _ uint, module string) (bool, error) {
	d.asked = append(d.asked, module)
	return false, nil
}

func (d *deniedModules) CheckEmployeeLimit(context.Context) (bool, error) { return true, nil }

// allowedModules grants every module.
type allowedModules struct{}

func (allowedModules) HasAccess(context.Context, uint, string) (bool, error) { return true, nil }
func (allowedModules) CheckEmployeeLimit(context.Context) (bool, error)      { return true, nil }

type activeAccounts struct{}

func (activeAccounts) IsUserActive(context.Context, uint) (bool, error) { return true, nil }

func TestPaidModuleRoutesRequireSubscription(t *testing.T) {
	jwt := testutil.NewTestJWT()

	tests := []struct {
		module     string
		path       string
		permission string
	}{
		{"overtime", "/api/v1/overtimes", constants.VIEW_OVERTIME},
		{"loan", "/api/v1/loans", constants.VIEW_LOAN},
		{"reimbursement", "/api/v1/reimbursements", constants.VIEW_REIMBURSEMENT},
		{"payroll", "/api/v1/payrolls", constants.VIEW_PAYROLL},
		{"contract", "/api/v1/contracts", constants.VIEW_CONTRACT},
		{"finance", "/api/v1/finances/transactions", constants.VIEW_FINANCE},
		{"recruitment", "/api/v1/recruitments/requisitions", constants.VIEW_REQUISITION},
		{"onboarding", "/api/v1/onboarding/workflows", constants.VIEW_ONBOARDING},
		{"asset", "/api/v1/assets", constants.VIEW_ASSET},
		{"tax", "/api/v1/admin/tax/ter-brackets", constants.VIEW_TAX_CONFIG},
		{"bpjs", "/api/v1/admin/bpjs/configs", constants.VIEW_BPJS_CONFIG},
	}

	for _, tt := range tests {
		t.Run(tt.module, func(t *testing.T) {
			access := &deniedModules{}
			router := newRouter(&bootstrap.Container{
				AuthMiddleware:         middleware.NewAuthMiddleware(jwt, activeAccounts{}),
				RateLimiterMiddleware:  middleware.NewRateLimiterMiddleware(),
				SubscriptionMiddleware: middleware.NewSubscriptionMiddleware(access),
			})
			router.setupRoutes()

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Authorization", "Bearer "+testutil.GenerateTestToken(t, jwt, 1, 1, false, "SUPERADMIN", []string{tt.permission}))
			rec := httptest.NewRecorder()

			// The handlers are nil, so reaching one means the route is not gated.
			assert.NotPanics(t, func() { router.app.ServeHTTP(rec, req) }, "request reached the handler")
			assert.Equal(t, http.StatusForbidden, rec.Code)
			assert.Equal(t, []string{tt.module}, access.asked)
		})
	}
}
