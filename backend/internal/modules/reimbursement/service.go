package reimbursement

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"gorm.io/gorm"
)

type Service interface {
	Create(ctx context.Context, req *ReimbursementRequest) error
	// GetReimburseDetail finds only records of ownerID, unless it is 0.
	GetReimburseDetail(ctx context.Context, id, ownerID uint) (*ReimbursementDetailResponse, error)
	GetReimbursements(ctx context.Context, filter ReimbursementFilter) ([]ReimbursementListResponse, *response.Meta, error)
	ProcessAction(ctx context.Context, req *ActionRequest) error
	Export(ctx context.Context, filter ReimbursementFilter) ([]byte, error)
}

type service struct {
	repo               Repository
	storage            StorageProvider
	notification       NotificationProvider
	user               UserProvider
	transactionManager infrastructure.TransactionManager
	excel              infrastructure.ExcelProvider
}

func NewService(repo Repository, storage StorageProvider, notification NotificationProvider, user UserProvider, transactionManager infrastructure.TransactionManager, excel infrastructure.ExcelProvider) Service {
	return &service{repo, storage, notification, user, transactionManager, excel}
}

func (s *service) Create(ctx context.Context, req *ReimbursementRequest) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		if req.UserID == 0 {
			return apperror.NotFound("Data pengguna tidak ditemukan")
		}

		ext := filepath.Ext(req.File.Filename)
		newFileName := fmt.Sprintf("%s%s", uuid.New().String(), ext)

		now := time.Now()
		objectName := fmt.Sprintf("reimbursements/%d/%02d/%s", now.Year(), now.Month(), newFileName)

		fileURL, err := s.storage.UploadFileMultipart(ctx, req.File, objectName)
		if err != nil {
			return fmt.Errorf("failed to upload proof: %w", err)
		}

		dateExpense, err := time.Parse(constants.DefaultTimeFormat, req.Date)
		if err != nil {
			return apperror.BadRequest("Format tanggal tidak valid")
		}

		reimburstment := &Reimbursement{
			CompanyID:     utils.GetCompanyIDFromCtx(ctx),
			UserID:        req.UserID,
			Title:         req.Title,
			Description:   req.Description,
			Amount:        req.Amount,
			DateOfExpense: dateExpense,
			ProofFileURL:  fileURL,
			Status:        constants.ReimbursementStatusPending,
		}

		err = s.repo.Create(ctx, reimburstment)
		if err != nil {
			return err
		}

		approvalUserIDs, err := s.user.FindApprovalUsers(ctx, string(constants.APPROVAL_REIMBURSEMENT))
		if err != nil {
			return err
		}

		go func() {
			_ = s.notification.BlastNotification(
				utils.DetachContext(ctx),
				approvalUserIDs,
				string(constants.NotificationTypeReimburseApprovalReq),
				"Pengajuan Reimbursement Baru",
				fmt.Sprintf("Karyawan mengajukan reimburse pada tanggal %s", req.Date),
				reimburstment.ID,
			)
		}()

		return nil
	})
}

func (s *service) GetReimburseDetail(ctx context.Context, id, ownerID uint) (*ReimbursementDetailResponse, error) {
	detail, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if ownerID != 0 && detail.UserID != ownerID {
		return nil, gorm.ErrRecordNotFound
	}

	if detail.User.ID == 0 {
		return nil, apperror.NotFound("Data karyawan tidak ditemukan")
	}

	rejectionReason := ""
	if detail.RejectionReason.Valid {
		rejectionReason = detail.RejectionReason.String
	}

	return &ReimbursementDetailResponse{
		ID:              detail.ID,
		Title:           detail.Title,
		Description:     detail.Description,
		Amount:          detail.Amount,
		DateOfExpense:   detail.DateOfExpense,
		ProofFileURL:    detail.ProofFileURL,
		Status:          string(detail.Status),
		RejectionReason: &rejectionReason,
		RequesterName:   detail.User.Username,
	}, nil
}

func (s *service) GetReimbursements(ctx context.Context, filter ReimbursementFilter) ([]ReimbursementListResponse, *response.Meta, error) {
	reimbursements, total, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return []ReimbursementListResponse{}, nil, nil
	}

	if len(reimbursements) == 0 {
		return []ReimbursementListResponse{}, nil, nil
	}

	var list []ReimbursementListResponse
	for _, rem := range reimbursements {
		list = append(list, ReimbursementListResponse{
			ID:            rem.ID,
			Title:         rem.Title,
			Amount:        rem.Amount,
			DateOfExpense: rem.DateOfExpense,
			ProofFileURL:  rem.ProofFileURL,
			Status:        string(rem.Status),
		})
	}

	meta := response.NewMetaOffset(filter.Page, filter.Limit, total)
	return list, meta, nil
}

func (s *service) ProcessAction(ctx context.Context, req *ActionRequest) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		data, err := s.repo.FindByID(ctx, req.ID)
		if err != nil {
			return err
		}

		// check data only reimburstment with status PENDING can do further process action
		if data.Status != constants.ReimbursementStatusPending {
			return apperror.Conflict("Reimbursement ini sudah diproses")
		}

		var (
			notificationType    constants.NotificationType
			notificationTitle   string
			notificationMessage string
		)
		switch constants.ReimbursementAction(req.Action) {
		case constants.ReimbursementActionApprove:
			data.Status = constants.ReimbursementStatusApproved
			data.ApprovedBy = &req.SuperAdminID

			notificationType = constants.NotificationTypeApproved
			notificationTitle = "Permintaan Disetujui"
			notificationMessage = "Reimburse Anda telah disetujui oleh Admin."
		case constants.ReimbursementActionReject:
			data.Status = constants.ReimbursementStatusRejected

			// if rejected, reason become required
			if req.RejectionReason == "" {
				return apperror.BadRequest("Alasan penolakan wajib diisi")
			}

			data.RejectionReason.String = req.RejectionReason
			data.RejectionReason.Valid = true

			notificationType = constants.NotificationTypeRejected
			notificationTitle = "Permintaan Ditolak"
			notificationMessage = "Reimburse Anda telah ditolak oleh Admin."
		default:
			return apperror.BadRequest("Aksi tidak dikenal")
		}

		err = s.repo.Update(ctx, data)
		if err != nil {
			return err
		}

		// send notification to requester
		go func() {
			_ = s.notification.SendNotification(
				utils.DetachContext(ctx),
				data.User.ID,
				string(notificationType),
				notificationTitle,
				notificationMessage,
				data.ID,
			)
		}()

		return nil
	})
}

func (s *service) Export(ctx context.Context, filter ReimbursementFilter) ([]byte, error) {
	filter.Page = 1
	filter.Limit = 999999

	reimbursements, _, err := s.repo.FindAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	headers := []string{
		"ID", "Karyawan", "Judul", "Nominal", "Tanggal Bon", "Status", "Alasan", "Dibuat Pada",
	}

	var rows [][]interface{}
	for _, rem := range reimbursements {
		empName := "-"
		if rem.User.Username != "" {
			empName = rem.User.Username
		}

		row := []interface{}{
			rem.ID,
			empName,
			rem.Title,
			rem.Amount,
			rem.DateOfExpense.Format("2006-01-02"),
			rem.Status,
			rem.Description,
			rem.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		rows = append(rows, row)
	}

	return s.excel.GenerateSimpleExcel("Reimbursements", headers, rows)
}
