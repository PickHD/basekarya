package payroll

import (
	"context"
	"fmt"

	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
)

// ErrPayrollLocked means the payroll must stay as it is.
var ErrPayrollLocked = apperror.Unprocessable("Payroll tidak bisa dihapus")

// DeleteDraft deletes one draft, so that it can be generated again.
func (s *service) DeleteDraft(ctx context.Context, id uint) error {
	payroll, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if payroll.Status != constants.PayrollStatusDraft {
		return ErrPayrollLocked.With("Payroll tidak bisa dihapus karena sudah dibayar")
	}

	years, err := s.findTaxYears(ctx, payroll.PeriodDate.Year())
	if err != nil {
		return err
	}
	if settledLater(years, *payroll) {
		return ErrPayrollLocked.With("Payroll tidak bisa dihapus karena PPh 21 sudah dihitung final di bulan setelahnya. Hapus payroll bulan itu dulu.")
	}

	deleted, err := s.repo.DeleteDrafts(ctx, []uint{id})
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrPayrollLocked.With("Payroll tidak bisa dihapus karena sudah bukan draft")
	}
	return nil
}

// DeleteDrafts deletes the drafts of a month, except those that a later settlement relies on.
func (s *service) DeleteDrafts(ctx context.Context, req *DeleteDraftsRequest) (*DeleteDraftsResponse, error) {
	drafts, err := s.repo.FindDrafts(ctx, req.Month, req.Year)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch draft payrolls: %w", err)
	}
	years, err := s.findTaxYears(ctx, req.Year)
	if err != nil {
		return nil, err
	}

	resp := &DeleteDraftsResponse{Warnings: []string{}}
	var ids []uint
	for _, draft := range drafts {
		if settledLater(years, draft) {
			name := fmt.Sprintf("Karyawan %d", draft.EmployeeID)
			if draft.Employee != nil {
				name = draft.Employee.FullName
			}
			resp.Warnings = append(resp.Warnings, fmt.Sprintf("%s tidak dihapus karena PPh 21 sudah dihitung final di bulan setelahnya", name))
			continue
		}
		ids = append(ids, draft.ID)
	}
	if len(ids) == 0 {
		return resp, nil
	}

	resp.DeletedCount, err = s.repo.DeleteDrafts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to delete draft payrolls: %w", err)
	}
	return resp, nil
}

// settledLater reports whether a later settlement was calculated from this payroll.
func settledLater(years map[uint]taxYear, p Payroll) bool {
	return years[p.EmployeeID].settledFrom(int(p.PeriodDate.Month()) + 1)
}
