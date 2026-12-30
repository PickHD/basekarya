package payroll

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/loan"
	"basekarya-backend/internal/modules/tax"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestService_GenerateAll(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		req        *GenerateRequest
		setupMocks func(*mockRepo, *mockUserProvider, *mockReimbursementProvider, *mockAttendanceProvider, *mockLoanProvider, *mockOvertimeProvider)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "success with one employee",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{
					{ID: 1, UserID: 10, BaseSalary: 5000000},
				}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool{}, nil)
				attend.On("GetBulkLateDuration", mock.Anything, 6, 2025).Return(map[uint]int{1: 30}, nil)
				reimburse.On("GetBulkApprovedAmount", mock.Anything, 6, 2025).Return(map[uint]float64{10: 200000}, nil)
				loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, mock.Anything).Return(map[uint]loan.Loan{}, nil)
				overtimeP.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, 6, 2025, mock.Anything).Return(map[uint]int{}, nil)
				repo.On("CreateBulk", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "success with overtime",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{
					{ID: 2, UserID: 20, BaseSalary: 5000000},
				}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool{}, nil)
				attend.On("GetBulkLateDuration", mock.Anything, 6, 2025).Return(map[uint]int{}, nil)
				reimburse.On("GetBulkApprovedAmount", mock.Anything, 6, 2025).Return(map[uint]float64{}, nil)
				loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, mock.Anything).Return(map[uint]loan.Loan{}, nil)
				overtimeP.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, 6, 2025, mock.Anything).Return(map[uint]int{2: 120}, nil)
				repo.On("CreateBulk", mock.Anything, mock.Anything).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "skip existing employee",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{
					{ID: 1, UserID: 10, BaseSalary: 5000000},
				}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool{1: true}, nil)
				attend.On("GetBulkLateDuration", mock.Anything, 6, 2025).Return(map[uint]int{}, nil)
				reimburse.On("GetBulkApprovedAmount", mock.Anything, 6, 2025).Return(map[uint]float64{}, nil)
				loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, mock.Anything).Return(map[uint]loan.Loan{}, nil)
				overtimeP.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, 6, 2025, mock.Anything).Return(map[uint]int{}, nil)
			},
			wantErr: false,
		},
		{
			name: "error fetch employees",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee(nil), errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "failed to fetch all employee active: db error",
		},
		{
			name: "error fetch existing",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{{ID: 1, BaseSalary: 5000000}}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool(nil), errors.New("db error"))
			},
			wantErr: true,
			errMsg:  "failed to fetch existing employee id: db error",
		},
		{
			name: "error fetch attendance",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{{ID: 1, BaseSalary: 5000000}}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool{}, nil)
				attend.On("GetBulkLateDuration", mock.Anything, 6, 2025).Return(map[uint]int(nil), errors.New("attend error"))
			},
			wantErr: true,
			errMsg:  "failed to fetch bulk late duration: attend error",
		},
		{
			name: "error fetch reimbursement",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{{ID: 1, BaseSalary: 5000000}}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool{}, nil)
				attend.On("GetBulkLateDuration", mock.Anything, 6, 2025).Return(map[uint]int{}, nil)
				reimburse.On("GetBulkApprovedAmount", mock.Anything, 6, 2025).Return(map[uint]float64(nil), errors.New("reimburse error"))
			},
			wantErr: true,
			errMsg:  "failed to fetch bulk approved amount: reimburse error",
		},
		{
			name: "error create bulk",
			req:  &GenerateRequest{Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo, userP *mockUserProvider, reimburse *mockReimbursementProvider, attend *mockAttendanceProvider, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider) {
				userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{{ID: 1, UserID: 10, BaseSalary: 5000000}}, nil)
				repo.On("GetExistingEmployeeID", mock.Anything, 6, 2025).Return(map[uint]bool{}, nil)
				attend.On("GetBulkLateDuration", mock.Anything, 6, 2025).Return(map[uint]int{}, nil)
				reimburse.On("GetBulkApprovedAmount", mock.Anything, 6, 2025).Return(map[uint]float64{}, nil)
				loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, mock.Anything).Return(map[uint]loan.Loan{}, nil)
				overtimeP.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, 6, 2025, mock.Anything).Return(map[uint]int{}, nil)
				repo.On("CreateBulk", mock.Anything, mock.Anything).Return(errors.New("insert error"))
			},
			wantErr: true,
			errMsg:  "insert error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, userP, reimburse, attend, _, _, _, _, loanP, overtimeP := newTestService()
			tt.setupMocks(repo, userP, reimburse, attend, loanP, overtimeP)

			resp, err := svc.GenerateAll(ctx, tt.req)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
				if resp != nil {
					assert.Equal(t, 2025, resp.Year)
					assert.Equal(t, 6, resp.Month)
				}
			}
		})
	}
}

func newTaxedPayrollService(taxP *mockTaxProvider) (Service, *mockRepo) {
	return newStatutoryPayrollService(taxP, nil, 0, 0)
}

func newStatutoryPayrollService(taxP TaxProvider, bpjsP BPJSProvider, reimbursed float64, overtimeMinutes int) (Service, *mockRepo) {
	repo, userP, attend := &mockRepo{}, &mockUserProvider{}, &mockAttendanceProvider{}
	reimburse, loanP, overtimeP := &mockReimbursementProvider{}, &mockLoanProvider{}, &mockOvertimeProvider{}

	userP.On("FindAllEmployeeActive", mock.Anything).Return([]user.Employee{
		{ID: 1, UserID: 10, FullName: "Siti", BaseSalary: 10000000, MaritalStatus: constants.MaritalStatusMarried, DependentsCount: 3},
	}, nil)
	repo.On("GetExistingEmployeeID", mock.Anything, 2, 2025).Return(map[uint]bool{}, nil)
	attend.On("GetBulkLateDuration", mock.Anything, 2, 2025).Return(map[uint]int{}, nil)
	reimburse.On("GetBulkApprovedAmount", mock.Anything, 2, 2025).Return(map[uint]float64{10: reimbursed}, nil)
	loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, mock.Anything).Return(map[uint]loan.Loan{}, nil)
	overtimeP.On("GetBulkActiveOvertimesByEmployeeIds", mock.Anything, 2, 2025, mock.Anything).Return(map[uint]int{1: overtimeMinutes}, nil)
	repo.On("CreateBulk", mock.Anything, mock.Anything).Return(nil)
	repo.On("FindTaxRecords", mock.Anything, 2025).Return([]TaxRecord{}, nil)
	repo.On("FindTaxOpeningBalances", mock.Anything, 2025).Return([]TaxOpeningBalance{}, nil)

	return NewService(repo, userP, reimburse, attend, nil, nil, nil, nil, nil, loanP, overtimeP, taxP, bpjsP), repo
}

func TestService_GenerateAll_UsesTaxRatesOfPayrollPeriod(t *testing.T) {
	taxP := &mockTaxProvider{}
	taxP.On("CalculateTER", mock.Anything, float64(10000000), constants.MaritalStatusMarried, 3, mock.Anything).
		Return(&tax.PPh21Result{MonthlyPPh21: 150000}, nil)
	svc, repo := newTaxedPayrollService(taxP)

	_, err := svc.GenerateAll(testutil.CtxWithTenant(1, 1, false), &GenerateRequest{Month: 2, Year: 2025})

	require.NoError(t, err)
	assert.Equal(t, "2025-02-28", taxP.Calls[0].Arguments.String(4))
	created := *repo.Calls[len(repo.Calls)-1].Arguments.Get(1).(*[]Payroll)
	require.Len(t, created, 1)
	assert.Equal(t, float64(9850000), created[0].NetSalary)
}

func TestService_GenerateAll_TaxesOvertimeAndEmployerPremiums(t *testing.T) {
	bpjsP := &mockBPJSProvider{}
	// BPJS is based on the base salary only, at the rates of the payroll period.
	bpjsP.On("CalculateAll", mock.Anything, float64(10000000), "2025-02-28").Return([]bpjs.BPJSComponent{
		{Type: "KESEHATAN", EmployeeAmount: 100000},
		{Type: "KESEHATAN", EmployerAmount: 400000, IsEmployerBorne: true},
		{Type: "JHT", EmployeeAmount: 200000},
		{Type: "JHT", EmployerAmount: 370000, IsEmployerBorne: true},
		{Type: "JKK", EmployerAmount: 54000, IsEmployerBorne: true},
		{Type: "JKM", EmployerAmount: 30000, IsEmployerBorne: true},
		{Type: "JP", EmployeeAmount: 100000},
		{Type: "JP", EmployerAmount: 200000, IsEmployerBorne: true},
	}, nil)
	taxP := &mockTaxProvider{}
	taxP.On("CalculateTER", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(&tax.PPh21Result{MonthlyPPh21: 200000}, nil)
	svc, repo := newStatutoryPayrollService(taxP, bpjsP, 750000, 60)

	_, err := svc.GenerateAll(testutil.CtxWithTenant(1, 1, false), &GenerateRequest{Month: 2, Year: 2025})

	require.NoError(t, err)
	overtime := 1.5 * 10000000.0 / 173
	// The reimbursement and the employer's JHT and JP contributions are not taxed.
	assert.InDelta(t, 10000000+overtime+400000+54000+30000, taxP.Calls[0].Arguments.Get(1), 0.01)
	// Employer premiums raise the tax base, not the take-home pay.
	created := *repo.Calls[len(repo.Calls)-1].Arguments.Get(1).(*[]Payroll)
	require.Len(t, created, 1)
	assert.InDelta(t, 10000000+overtime+750000-400000-200000, created[0].NetSalary, 0.01)
}

func TestService_GenerateAll_StopsWhenBPJSCannotBeCalculated(t *testing.T) {
	bpjsP := &mockBPJSProvider{}
	bpjsP.On("CalculateAll", mock.Anything, mock.Anything, mock.Anything).Return(nil, errors.New("no BPJS rates found"))
	taxP := &mockTaxProvider{}
	taxP.On("CalculateTER", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(&tax.PPh21Result{}, nil)
	svc, repo := newStatutoryPayrollService(taxP, bpjsP, 0, 0)

	resp, err := svc.GenerateAll(testutil.CtxWithTenant(1, 1, false), &GenerateRequest{Month: 2, Year: 2025})

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "Siti")
	assert.Contains(t, err.Error(), "no BPJS rates found")
	repo.AssertNotCalled(t, "CreateBulk", mock.Anything, mock.Anything)
}

func TestService_GenerateAll_StopsWhenTaxCannotBeCalculated(t *testing.T) {
	taxP := &mockTaxProvider{}
	taxP.On("CalculateTER", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, errors.New("no TER brackets found for category C"))
	svc, repo := newTaxedPayrollService(taxP)

	resp, err := svc.GenerateAll(testutil.CtxWithTenant(1, 1, false), &GenerateRequest{Month: 2, Year: 2025})

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "Siti")
	assert.Contains(t, err.Error(), "no TER brackets found for category C")
	repo.AssertNotCalled(t, "CreateBulk", mock.Anything, mock.Anything)
}

func TestService_GetList(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		filter     *PayrollFilter
		setupMocks func(*mockRepo)
		wantLen    int
		wantErr    bool
	}{
		{
			name:   "success with data",
			filter: &PayrollFilter{Page: 1, Limit: 10, Month: 6, Year: 2025},
			setupMocks: func(repo *mockRepo) {
				repo.On("FindAll", mock.Anything, mock.AnythingOfType("*payroll.PayrollFilter")).Return([]Payroll{
					{
						ID: 1, PeriodDate: time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local),
						NetSalary: 5000000, Status: constants.PayrollStatusDraft,
						Employee: &user.Employee{FullName: "John Doe", NIK: "EMP001"},
					},
				}, int64(1), nil)
			},
			wantLen: 1,
			wantErr: false,
		},
		{
			name:   "success empty",
			filter: &PayrollFilter{Page: 1, Limit: 10},
			setupMocks: func(repo *mockRepo) {
				repo.On("FindAll", mock.Anything, mock.AnythingOfType("*payroll.PayrollFilter")).Return([]Payroll{}, int64(0), nil)
			},
			wantLen: 0,
			wantErr: false,
		},
		{
			name:   "error repo fails",
			filter: &PayrollFilter{Page: 1, Limit: 10},
			setupMocks: func(repo *mockRepo) {
				repo.On("FindAll", mock.Anything, mock.AnythingOfType("*payroll.PayrollFilter")).Return([]Payroll(nil), int64(0), errors.New("db error"))
			},
			wantLen: 0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, _, _, _, _, _, _ := newTestService()
			tt.setupMocks(repo)

			list, meta, err := svc.GetList(ctx, tt.filter)

			if tt.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Len(t, list, tt.wantLen)
				if tt.wantLen > 0 {
					assert.NotNil(t, meta)
				}
			}
		})
	}
}

func TestService_GetDetail(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		id         uint
		setupMocks func(*mockRepo)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "success",
			id:   1,
			setupMocks: func(repo *mockRepo) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&Payroll{
					ID: 1, BaseSalary: 5000000, TotalAllowance: 5500000, TotalDeduction: 500000, NetSalary: 5000000,
					PeriodDate: time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local),
					Status:     constants.PayrollStatusDraft,
					Employee: &user.Employee{
						ID: 1, FullName: "John Doe", NIK: "EMP001",
						BankName: "BCA", BankAccountNumber: "1234567890", BankAccountHolder: "John Doe",
					},
					Details: []PayrollDetail{
						{ID: 1, PayrollID: 1, Title: "Base Salary", Type: constants.DetailTypeAllowance, Amount: 5000000},
					},
				}, nil)
			},
			wantErr: false,
		},
		{
			name: "error not found",
			id:   999,
			setupMocks: func(repo *mockRepo) {
				repo.On("FindByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "record not found",
		},
		{
			name: "error employee nil",
			id:   2,
			setupMocks: func(repo *mockRepo) {
				repo.On("FindByID", mock.Anything, uint(2)).Return(&Payroll{
					ID:       2,
					Employee: nil,
				}, nil)
			},
			wantErr: true,
			errMsg:  "Data karyawan tidak ditemukan",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, _, _, _, _, _, _ := newTestService()
			tt.setupMocks(repo)

			resp, err := svc.GetDetail(ctx, tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
				require.NotNil(t, resp)
				assert.Equal(t, tt.id, resp.ID)
				assert.Equal(t, "John Doe", resp.EmployeeName)
			}
		})
	}
}

func payslipDetails() []PayrollDetail {
	return []PayrollDetail{
		{ID: 1, PayrollID: 1, Title: "Base Salary", Type: constants.DetailTypeAllowance, Amount: 5000000},
		{ID: 2, PayrollID: 1, Title: "BPJS JHT", Type: constants.DetailTypeDeduction, Amount: 100000},
		{ID: 3, PayrollID: 1, Title: "BPJS JHT (Employer)", Type: constants.DetailTypeAllowance, Amount: 185000, IsEmployerBorne: true},
	}
}

func TestService_GetDetail_MarksEmployerBorneLines(t *testing.T) {
	svc, repo, _, _, _, _, _, _, _, _, _ := newTestService()
	repo.On("FindByID", mock.Anything, uint(1)).Return(&Payroll{ID: 1, Employee: &user.Employee{ID: 1}, Details: payslipDetails()}, nil)

	resp, err := svc.GetDetail(testutil.CtxWithTenant(1, 1, false), 1)

	require.NoError(t, err)
	body, err := json.Marshal(resp.Details)
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"id": 1, "payroll_id": 1, "title": "Base Salary", "type": "ALLOWANCE", "amount": 5000000, "is_employer_borne": false},
		{"id": 2, "payroll_id": 1, "title": "BPJS JHT", "type": "DEDUCTION", "amount": 100000, "is_employer_borne": false},
		{"id": 3, "payroll_id": 1, "title": "BPJS JHT (Employer)", "type": "ALLOWANCE", "amount": 185000, "is_employer_borne": true}
	]`, string(body))
}

func TestSplitPayslipLines(t *testing.T) {
	d := payslipDetails()

	earnings, deductions, employerPaid := splitPayslipLines(d)

	assert.Equal(t, []PayrollDetail{d[0]}, earnings)
	assert.Equal(t, []PayrollDetail{d[1]}, deductions)
	assert.Equal(t, []PayrollDetail{d[2]}, employerPaid)
}

func TestService_MarkAsPaid(t *testing.T) {
	ctx := testutil.CtxWithTenant(1, 1, false)

	tests := []struct {
		name       string
		id         uint
		setupMocks func(*mockRepo, *mockLoanProvider, *mockOvertimeProvider, *mockNotificationProvider)
		wantErr    bool
		errMsg     string
	}{
		{
			name: "success draft to paid",
			id:   1,
			setupMocks: func(repo *mockRepo, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider, notif *mockNotificationProvider) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&Payroll{
					ID: 1, EmployeeID: 1,
					PeriodDate: time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local),
					Status:     constants.PayrollStatusDraft,
					Employee:   &user.Employee{UserID: 10},
					Details:    []PayrollDetail{},
				}, nil)
				repo.On("UpdateStatus", mock.Anything, uint(1), constants.PayrollStatusPaid).Return(nil)
				overtimeP.On("UpdateBulkStatusByEmployeeId", mock.Anything, uint(1), 6, 2025, constants.OvertimeStatusPaid).Return(nil)
				notif.On("SendNotification", mock.Anything, uint(10), mock.Anything, mock.Anything, mock.Anything, uint(1)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "already paid",
			id:   2,
			setupMocks: func(repo *mockRepo, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider, notif *mockNotificationProvider) {
				repo.On("FindByID", mock.Anything, uint(2)).Return(&Payroll{
					ID:       2,
					Status:   constants.PayrollStatusPaid,
					Employee: &user.Employee{UserID: 10},
					Details:  []PayrollDetail{},
				}, nil)
			},
			wantErr: false,
		},
		{
			name: "success with loan deduction",
			id:   3,
			setupMocks: func(repo *mockRepo, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider, notif *mockNotificationProvider) {
				repo.On("FindByID", mock.Anything, uint(3)).Return(&Payroll{
					ID: 3, EmployeeID: 5,
					PeriodDate: time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local),
					Status:     constants.PayrollStatusDraft,
					Employee:   &user.Employee{UserID: 10},
					Details: []PayrollDetail{
						{Title: "Potongan Kasbon", Type: constants.DetailTypeDeduction, Amount: 500000},
					},
				}, nil)
				repo.On("UpdateStatus", mock.Anything, uint(3), constants.PayrollStatusPaid).Return(nil)
				loanP.On("GetBulkActiveLoansByEmployeeIds", mock.Anything, []uint{5}).Return(map[uint]loan.Loan{
					5: {ID: 1, InstallmentAmount: 500000, RemainingAmount: 1000000},
				}, nil)
				loanP.On("Update", mock.Anything, mock.AnythingOfType("*loan.Loan")).Return(nil)
				overtimeP.On("UpdateBulkStatusByEmployeeId", mock.Anything, uint(5), 6, 2025, constants.OvertimeStatusPaid).Return(nil)
				notif.On("SendNotification", mock.Anything, uint(10), mock.Anything, mock.Anything, mock.Anything, uint(3)).Return(nil)
			},
			wantErr: false,
		},
		{
			name: "error find by id",
			id:   999,
			setupMocks: func(repo *mockRepo, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider, notif *mockNotificationProvider) {
				repo.On("FindByID", mock.Anything, uint(999)).Return(nil, gorm.ErrRecordNotFound)
			},
			wantErr: true,
			errMsg:  "record not found",
		},
		{
			name: "error update status",
			id:   1,
			setupMocks: func(repo *mockRepo, loanP *mockLoanProvider, overtimeP *mockOvertimeProvider, notif *mockNotificationProvider) {
				repo.On("FindByID", mock.Anything, uint(1)).Return(&Payroll{
					ID: 1, EmployeeID: 1,
					PeriodDate: time.Date(2025, 6, 1, 0, 0, 0, 0, time.Local),
					Status:     constants.PayrollStatusDraft,
					Employee:   &user.Employee{UserID: 10},
					Details:    []PayrollDetail{},
				}, nil)
				repo.On("UpdateStatus", mock.Anything, uint(1), constants.PayrollStatusPaid).Return(errors.New("update error"))
			},
			wantErr: true,
			errMsg:  "update error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, _, notif, _, _, loanP, overtimeP := newTestService()
			tt.setupMocks(repo, loanP, overtimeP, notif)

			err := svc.MarkAsPaid(ctx, tt.id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}

			time.Sleep(50 * time.Millisecond)
		})
	}
}
