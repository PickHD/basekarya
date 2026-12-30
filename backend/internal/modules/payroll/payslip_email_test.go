package payroll

import (
	"testing"
	"time"

	"basekarya-backend/internal/modules/company"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestService_BlastPayslipEmail(t *testing.T) {
	t.Chdir("../../..") // the PDF reads its fonts from there
	svc, repo, _, _, _, companies, _, _, email, _, _ := newTestService()
	repo.On("FindByID", mock.Anything, uint(1)).Return(&Payroll{
		ID: 1, CompanyID: 2, Status: constants.PayrollStatusPaid,
		PeriodDate: time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC),
		Employee:   &user.Employee{FullName: "Siti <b>Aminah</b>", Email: "siti@example.com"},
	}, nil)
	companies.On("FindByID", mock.Anything, uint(2)).Return(&company.Company{ID: 2, Name: "PT Maju"}, nil)
	var body string
	var pdf []byte
	email.On("SendWithAttachment", "siti@example.com", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil).
		Run(func(args mock.Arguments) { body, pdf = args.String(2), args.Get(4).([]byte) })

	require.NoError(t, svc.BlastPayslipEmail(testutil.CtxWithTenant(1, 2, false), 1))

	assert.Contains(t, body, `<div class="header">`)
	assert.Contains(t, body, "Halo Siti &lt;b&gt;Aminah&lt;/b&gt;,")
	assert.Contains(t, body, "November 2026")
	assert.NotEmpty(t, pdf)
}
