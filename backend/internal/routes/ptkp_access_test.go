package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"basekarya-backend/internal/bootstrap"
	"basekarya-backend/internal/middleware"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// PTKP thresholds are shared by all companies, so a company must not change them.
func TestPTKPRoutes_OnlyPlatformAdminsChangeThem(t *testing.T) {
	const body = `{"code":"TK/0","annual_amount":60000000,"effective_year":2026}`
	requests := []struct {
		method, path string
		company      int
		platform     int
	}{
		{http.MethodGet, "/api/v1/admin/tax/ptkp-configs", http.StatusOK, http.StatusOK},
		{http.MethodPost, "/api/v1/admin/tax/ptkp-configs", http.StatusForbidden, http.StatusCreated},
		{http.MethodPut, "/api/v1/admin/tax/ptkp-configs/1", http.StatusForbidden, http.StatusOK},
		{http.MethodDelete, "/api/v1/admin/tax/ptkp-configs/1", http.StatusForbidden, http.StatusOK},
	}
	cfg := testutil.NewTestConfig()
	cfg.FileUpload.MaxRequestBodySizeMB = 1
	jwt := testutil.NewTestJWT()
	permissions := []string{constants.VIEW_TAX_CONFIG, constants.MANAGE_TAX_CONFIG}

	for _, tt := range requests {
		for _, platformAdmin := range []bool{false, true} {
			name, want := "company admin", tt.company
			if platformAdmin {
				name, want = "platform admin", tt.platform
			}
			t.Run(tt.method+" "+name, func(t *testing.T) {
				tdb := testutil.NewTestDB(&tax.PTKPConfig{})
				t.Cleanup(tdb.Close)
				require.NoError(t, tdb.DB.Create(&tax.PTKPConfig{ID: 1, Code: "TK/0", AnnualAmount: 54000000, EffectiveYear: 2016}).Error)
				router := newRouter(&bootstrap.Container{
					Config:                 cfg,
					AuthMiddleware:         middleware.NewAuthMiddleware(jwt, activeAccounts{}),
					RateLimiterMiddleware:  middleware.NewRateLimiterMiddleware(),
					SubscriptionMiddleware: middleware.NewSubscriptionMiddleware(allowedModules{}),
					TaxHandler:             tax.NewHandler(tax.NewService(tax.NewRepository(tdb.DB))),
				})
				router.setupMiddleware()
				router.setupRoutes()
				req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(body))
				req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
				req.Header.Set("Authorization", "Bearer "+testutil.GenerateTestToken(t, jwt, 1, 1, platformAdmin, "ADMIN", permissions))
				rec := httptest.NewRecorder()

				router.app.ServeHTTP(rec, req)

				assert.Equal(t, want, rec.Code, rec.Body.String())
				var changed int64
				require.NoError(t, tdb.DB.Unscoped().Model(&tax.PTKPConfig{}).
					Where("id <> 1 OR annual_amount <> 54000000 OR deleted_at IS NOT NULL").Count(&changed).Error)
				assert.Equal(t, platformAdmin && tt.method != http.MethodGet, changed > 0)
			})
		}
	}
}
