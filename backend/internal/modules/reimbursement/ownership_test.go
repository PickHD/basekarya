package reimbursement

import (
	"net/http"
	"testing"

	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/internal/testutil"
	"basekarya-backend/pkg/constants"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestHandler_GetDetail_LimitsToOwnRecords(t *testing.T) {
	tests := []struct {
		name        string
		permissions []string
		wantOwner   uint
	}{
		{"own records only", []string{constants.VIEW_SELF_REIMBURSEMENT}, 5},
		{"all records", []string{constants.VIEW_SELF_REIMBURSEMENT, constants.VIEW_REIMBURSEMENT}, 0},
		{"approver", []string{constants.VIEW_SELF_REIMBURSEMENT, constants.APPROVAL_REIMBURSEMENT}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mockService)
			svc.On("GetReimburseDetail", mock.Anything, uint(1), mock.Anything).Return(&ReimbursementDetailResponse{ID: 1}, nil)
			at := testutil.NewAPITest(t, http.MethodGet, "/:id", nil).
				WithPathParams(map[string]string{"id": "1"}).
				WithAuthContext(&infrastructure.MyClaims{UserID: 5, Permissions: tt.permissions})

			rec, err := at.Execute(NewHandler(svc).GetDetail)

			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, rec.Code)
			svc.AssertCalled(t, "GetReimburseDetail", mock.Anything, uint(1), tt.wantOwner)
		})
	}
}

func TestService_GetReimburseDetail_ChecksTheOwner(t *testing.T) {
	tests := []struct {
		name    string
		ownerID uint
		wantErr error
	}{
		{"owner", 5, nil},
		{"someone else", 6, gorm.ErrRecordNotFound},
		{"not limited", 0, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, repo, _, _, _, _, _ := newTestReimbursementService()
			repo.On("FindByID", mock.Anything, uint(1)).Return(&Reimbursement{ID: 1, UserID: 5, User: user.User{ID: 5}}, nil)

			detail, err := svc.GetReimburseDetail(testutil.CtxWithTenant(1, tt.ownerID, false), 1, tt.ownerID)

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantErr == nil, detail != nil)
		})
	}
}
