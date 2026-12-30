package payroll

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestHandler_Generate(t *testing.T) {
	tests := []struct {
		name       string
		body       interface{}
		setupMocks func(*mockService)
		wantStatus int
	}{
		{
			name: "success",
			body: GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(svc *mockService) {
				svc.On("GenerateAll", mock.Anything, mock.AnythingOfType("*payroll.GenerateRequest")).Return(&GenerateResponse{
					SuccessCount: 1, Month: 6, Year: 2025,
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "service error",
			body: GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(svc *mockService) {
				svc.On("GenerateAll", mock.Anything, mock.AnythingOfType("*payroll.GenerateRequest")).Return(nil, errors.New("db error"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setupMocks(svc)
			handler := NewHandler(svc)

			at := testutil.NewAPITest(t, http.MethodPost, "/api/payroll/generate", tt.body)
			employeeID := uint(1)
			at.WithAuthContext(&infrastructure.MyClaims{
				UserID:     1,
				CompanyID:  1,
				EmployeeID: &employeeID,
			})

			rec, err := at.Execute(handler.Generate)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp map[string]interface{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			if tt.wantStatus < 400 {
				assert.Nil(t, resp["error"])
			}
		})
	}
}

func TestHandler_GetList(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		setupMocks func(*mockService)
		wantStatus int
	}{
		{
			name:  "success",
			query: "?month=6&year=2025&page=1&limit=10",
			setupMocks: func(svc *mockService) {
				svc.On("GetList", mock.Anything, mock.AnythingOfType("*payroll.PayrollFilter")).Return([]PayrollListResponse{
					{ID: 1, EmployeeName: "John Doe", NetSalary: 5000000, Status: "DRAFT"},
				}, &response.Meta{Page: 1, Limit: 10, TotalData: 1}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:  "service error",
			query: "?month=6&year=2025&page=1&limit=10",
			setupMocks: func(svc *mockService) {
				svc.On("GetList", mock.Anything, mock.AnythingOfType("*payroll.PayrollFilter")).Return([]PayrollListResponse(nil), (*response.Meta)(nil), errors.New("db error"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setupMocks(svc)
			handler := NewHandler(svc)

			at := testutil.NewAPITest(t, http.MethodGet, "/api/payroll"+tt.query, nil)
			employeeID := uint(1)
			at.WithAuthContext(&infrastructure.MyClaims{
				UserID:     1,
				CompanyID:  1,
				EmployeeID: &employeeID,
			})

			rec, err := at.Execute(handler.GetList)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp map[string]interface{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			if tt.wantStatus < 400 {
				assert.Nil(t, resp["error"])
			}
		})
	}
}

func TestHandler_GetDetail(t *testing.T) {
	tests := []struct {
		name       string
		pathParams map[string]string
		setupMocks func(*mockService)
		wantStatus int
	}{
		{
			name:       "success",
			pathParams: map[string]string{"id": "1"},
			setupMocks: func(svc *mockService) {
				svc.On("GetDetail", mock.Anything, uint(1)).Return(&PayrollDetailResponse{
					ID: 1, EmployeeName: "John Doe", NetSalary: 5000000, Status: "DRAFT",
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "service error",
			pathParams: map[string]string{"id": "1"},
			setupMocks: func(svc *mockService) {
				svc.On("GetDetail", mock.Anything, uint(1)).Return(nil, errors.New("not found"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "invalid id",
			pathParams: map[string]string{"id": "abc"},
			setupMocks: func(svc *mockService) {},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setupMocks(svc)
			handler := NewHandler(svc)

			at := testutil.NewAPITest(t, http.MethodGet, "/api/payroll/:id", nil)
			at.WithPathParams(tt.pathParams)

			rec, err := at.Execute(handler.GetDetail)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp map[string]interface{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		})
	}
}

func TestHandler_MarkAsPaid(t *testing.T) {
	tests := []struct {
		name       string
		pathParams map[string]string
		setupMocks func(*mockService)
		wantStatus int
	}{
		{
			name:       "success",
			pathParams: map[string]string{"id": "1"},
			setupMocks: func(svc *mockService) {
				svc.On("MarkAsPaid", mock.Anything, uint(1)).Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "service error",
			pathParams: map[string]string{"id": "1"},
			setupMocks: func(svc *mockService) {
				svc.On("MarkAsPaid", mock.Anything, uint(1)).Return(errors.New("db error"))
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "invalid id",
			pathParams: map[string]string{"id": "abc"},
			setupMocks: func(svc *mockService) {},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setupMocks(svc)
			handler := NewHandler(svc)

			at := testutil.NewAPITest(t, http.MethodPut, "/api/payroll/:id/paid", nil)
			at.WithPathParams(tt.pathParams)

			rec, err := at.Execute(handler.MarkAsPaid)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			var resp map[string]interface{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
		})
	}
}

func TestHandler_DownloadPayslipPDF(t *testing.T) {
	tests := []struct {
		name       string
		pathParams map[string]string
		setupMocks func(*mockService)
		wantStatus int
	}{
		{
			name:       "invalid id",
			pathParams: map[string]string{"id": "abc"},
			setupMocks: func(svc *mockService) {},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "service error",
			pathParams: map[string]string{"id": "1"},
			setupMocks: func(svc *mockService) {
				svc.On("GeneratePayslipPDF", mock.Anything, uint(1), uint(0)).Return(nil, nil, errors.New("not found"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setupMocks(svc)
			handler := NewHandler(svc)

			at := testutil.NewAPITest(t, http.MethodGet, "/api/payroll/:id/payslip-pdf", nil)
			at.WithPathParams(tt.pathParams)

			at.WithAuthContext(&infrastructure.MyClaims{UserID: 5, Permissions: []string{constants.VIEW_PAYROLL}})
			rec, err := at.Execute(handler.DownloadPayslipPDF)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

func TestHandler_BlastPayslipEmail(t *testing.T) {
	tests := []struct {
		name       string
		pathParams map[string]string
		setupMocks func(*mockService)
		wantStatus int
	}{
		{
			name:       "success",
			pathParams: map[string]string{"id": "1"},
			setupMocks: func(svc *mockService) {
				svc.On("BlastPayslipEmail", mock.Anything, uint(1)).Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid id",
			pathParams: map[string]string{"id": "abc"},
			setupMocks: func(svc *mockService) {},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			tt.setupMocks(svc)
			handler := NewHandler(svc)

			at := testutil.NewAPITest(t, http.MethodPost, "/api/payroll/:id/blast-email", nil)
			at.WithPathParams(tt.pathParams)

			rec, err := at.Execute(handler.BlastPayslipEmail)
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)

			time.Sleep(50 * time.Millisecond)
		})
	}
}

func TestHandler_Generate_ExplainsWhatToFix(t *testing.T) {
	missing := []IncompleteTaxYear{{EmployeeID: 2, EmployeeName: "Budi", EmployeeNIK: "EMP002", MissingMonths: []int{1, 2}}}
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{"tax rates missing", fmt.Errorf("failed to calculate PPh 21 for employee Siti: %w", tax.ErrRatesNotFound), http.StatusUnprocessableEntity, "employee Siti"},
		{"BPJS rates missing", fmt.Errorf("failed to calculate BPJS for employee Siti: %w", bpjs.ErrRatesNotFound), http.StatusUnprocessableEntity, "employee Siti"},
		{"invalid tax data", fmt.Errorf("%w: fix Siti", ErrInvalidTaxData), http.StatusUnprocessableEntity, "fix Siti"},
		{"incomplete year", &IncompleteTaxYearError{Employees: missing}, http.StatusConflict, "Budi"},
		{"internal error stays hidden", errors.New("dial tcp 10.0.0.1"), http.StatusInternalServerError, "internal server error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			svc.On("GenerateAll", mock.Anything, mock.Anything).Return(nil, tt.err)
			at := testutil.NewAPITest(t, http.MethodPost, "/api/payroll/generate", GenerateRequest{Month: 12, Year: 2026})

			rec, err := at.Execute(NewHandler(svc).Generate)

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)
			var body struct {
				Message string `json:"message"`
				Data    struct {
					Employees []IncompleteTaxYear `json:"employees"`
				} `json:"data"`
			}
			testutil.DecodeResponse(t, rec, &body)
			assert.Contains(t, body.Message, tt.wantMessage)
			if tt.wantStatus == http.StatusConflict {
				assert.Equal(t, missing, body.Data.Employees)
			}
		})
	}
}

func TestHandler_Generate_RejectsInvalidPeriod(t *testing.T) {
	svc := new(mockService)
	at := testutil.NewAPITest(t, http.MethodPost, "/api/payroll/generate", GenerateRequest{Month: 13, Year: 2026})

	rec, err := at.Execute(NewHandler(svc).Generate)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	svc.AssertNotCalled(t, "GenerateAll", mock.Anything, mock.Anything)
}

func TestHandler_SaveTaxOpeningBalance(t *testing.T) {
	valid := func() map[string]interface{} {
		return map[string]interface{}{
			"employee_id": 1, "year": 2026, "from_month": 1, "until_month": 6,
			"taxable_gross": 60000000, "pension_contribution": 0, "pph21_amount": 0,
		}
	}
	tests := []struct {
		name       string
		field      string
		value      interface{}
		serviceErr error
		wantStatus int
	}{
		{name: "zero contribution and tax are valid", wantStatus: http.StatusOK},
		{name: "missing tax", field: "pph21_amount", wantStatus: http.StatusBadRequest},
		{name: "negative tax", field: "pph21_amount", value: -1, wantStatus: http.StatusBadRequest},
		{name: "months reversed", field: "from_month", value: 7, wantStatus: http.StatusBadRequest},
		{name: "December cannot be covered", field: "until_month", value: 12, wantStatus: http.StatusBadRequest},
		{name: "refused by the service", serviceErr: fmt.Errorf("%w: already settled", ErrInvalidTaxData), wantStatus: http.StatusUnprocessableEntity},
		{name: "internal error", serviceErr: errors.New("db error"), wantStatus: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			svc.On("SaveTaxOpeningBalance", mock.Anything, mock.Anything).Return(tt.serviceErr)
			body := valid()
			if tt.field != "" {
				body[tt.field] = tt.value
			}
			at := testutil.NewAPITest(t, http.MethodPut, "/api/payrolls/tax-opening-balances", body)

			rec, err := at.Execute(NewHandler(svc).SaveTaxOpeningBalance)

			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

func TestHandler_ListAndDeleteTaxOpeningBalances(t *testing.T) {
	svc := new(mockService)
	svc.On("ListTaxOpeningBalances", mock.Anything, 2026).Return([]TaxOpeningBalanceResponse{{EmployeeID: 1}}, nil)
	svc.On("DeleteTaxOpeningBalance", mock.Anything, uint(1), 2026).Return(nil)

	rec, err := testutil.NewAPITest(t, http.MethodGet, "/api/payrolls/tax-opening-balances?year=2026", nil).Execute(NewHandler(svc).ListTaxOpeningBalances)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)

	rec, err = testutil.NewAPITest(t, http.MethodGet, "/api/payrolls/tax-opening-balances", nil).Execute(NewHandler(svc).ListTaxOpeningBalances)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	at := testutil.NewAPITest(t, http.MethodDelete, "/api/payrolls/tax-opening-balances/1?year=2026", nil).WithPathParams(map[string]string{"employee_id": "1"})
	rec, err = at.Execute(NewHandler(svc).DeleteTaxOpeningBalance)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}
