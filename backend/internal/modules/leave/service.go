package leave

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/internal/modules/attendance"
	"basekarya-backend/internal/modules/master"
	"basekarya-backend/internal/modules/user"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"bytes"
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type Service interface {
	Apply(ctx context.Context, req *ApplyRequest) error
	RequestAction(ctx context.Context, req *LeaveActionRequest) error
	GetList(ctx context.Context, filter *LeaveFilter) ([]LeaveRequestListResponse, *response.Meta, error)
	// GetDetail finds only records of ownerID, unless it is 0.
	GetDetail(ctx context.Context, id, ownerID uint) (*LeaveRequestDetailResponse, error)
	GenerateInitialBalance(ctx context.Context, employeeID uint) error
	GenerateAnnualBalance(ctx context.Context) error
	Export(ctx context.Context, filter *LeaveFilter) ([]byte, error)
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

func (s *service) Apply(ctx context.Context, req *ApplyRequest) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		// parse date
		start, err := time.Parse(constants.DefaultTimeFormat, req.StartDate)
		if err != nil {
			return apperror.BadRequest("Format tanggal mulai tidak valid")
		}
		end, err := time.Parse(constants.DefaultTimeFormat, req.EndDate)
		if err != nil {
			return apperror.BadRequest("Format tanggal selesai tidak valid")
		}

		if end.Before(start) {
			return apperror.BadRequest("Tanggal selesai tidak boleh sebelum tanggal mulai")
		}

		// calculate total days
		totalDays := int(end.Sub(start).Hours()/24) + 1

		// check balance still available or not
		balance, err := s.repo.GetBalance(ctx, req.EmployeeID, req.LeaveTypeID, start.Year())
		if err != nil {
			return apperror.IfMissing(err, "Anda belum punya jatah cuti ini untuk tahun tersebut")
		}

		if balance.QuotaLeft < totalDays {
			return apperror.Unprocessable("Sisa cuti Anda tidak cukup")
		}

		attachmentUrl := ""
		if req.AttachmentBase64 != "" {
			// construct attachment_base64 if not empty
			imgBytes, err := utils.DecodeBase64Image(req.AttachmentBase64)
			if err != nil {
				return apperror.BadRequest("Lampiran tidak valid")
			}

			imageReader := bytes.NewReader(imgBytes)
			now := time.Now()
			todayString := now.Format(constants.DefaultTimeFormat)
			fileName := fmt.Sprintf("leaves/%d/%s-%d.jpg", req.EmployeeID, todayString, now.Unix())

			attachmentUrl, err = s.storage.UploadFileByte(ctx, fmt.Sprintf("in-%s", fileName), imageReader, int64(len(imgBytes)), "image/jpg")
			if err != nil {
				return err
			}
		}

		// construct leave request and save it to db
		leaveReq := &LeaveRequest{
			CompanyID:     utils.GetCompanyIDFromCtx(ctx),
			UserID:        req.UserID,
			EmployeeID:    req.EmployeeID,
			LeaveTypeID:   req.LeaveTypeID,
			StartDate:     start,
			EndDate:       end,
			TotalDays:     totalDays,
			Reason:        req.Reason,
			AttachmentURL: attachmentUrl,
			Status:        constants.LeaveStatusPending,
		}

		err = s.repo.CreateRequest(ctx, leaveReq)
		if err != nil {
			return err
		}

		approvalUserIDs, err := s.user.FindApprovalUsers(ctx, string(constants.APPROVAL_LEAVE))
		if err != nil {
			return err
		}

		go func() {
			_ = s.notification.BlastNotification(
				utils.DetachContext(ctx),
				approvalUserIDs,
				string(constants.NotificationTypeLeaveApprovalReq),
				"Pengajuan Cuti Baru",
				fmt.Sprintf("Karyawan mengajukan cuti pada tanggal %s s.d %s", req.StartDate, req.EndDate),
				leaveReq.ID,
			)
		}()
		return nil
	})
}

func (s *service) RequestAction(ctx context.Context, req *LeaveActionRequest) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		leaveRequest, err := s.repo.FindRequestByID(ctx, req.RequestID)
		if err != nil {
			return err
		}

		if leaveRequest.Status != constants.LeaveStatusPending {
			return apperror.Conflict("Pengajuan cuti ini sudah diproses")
		}

		var (
			notificationType    constants.NotificationType
			notificationTitle   string
			notificationMessage string
		)
		switch constants.LeaveAction(req.Action) {
		case constants.LeaveActionApprove:
			shouldDeduct := leaveRequest.LeaveType.IsDeducted
			if shouldDeduct {
				balance, err := s.repo.GetBalance(ctx, leaveRequest.EmployeeID, leaveRequest.LeaveTypeID, leaveRequest.StartDate.Year())
				if err != nil {
					return apperror.IfMissing(err, "Karyawan ini belum punya jatah cuti untuk tahun tersebut")
				}
				if balance.QuotaLeft < leaveRequest.TotalDays {
					return apperror.Unprocessable("Sisa cuti karyawan ini tidak cukup")
				}
			}

			var attendanceRecords []attendance.Attendance

			currentDate := leaveRequest.StartDate
			for !currentDate.After(leaveRequest.EndDate) {

				if currentDate.Weekday() == time.Saturday || currentDate.Weekday() == time.Sunday {
					currentDate = currentDate.AddDate(0, 0, 1)
					continue
				}

				status := constants.AttendanceStatusExcused
				if leaveRequest.LeaveType.Name == "Sick" {
					status = constants.AttendanceStatusSick
				}

				att := attendance.Attendance{
					CompanyID:          utils.GetCompanyIDFromCtx(ctx),
					EmployeeID:         leaveRequest.EmployeeID,
					ShiftID:            leaveRequest.Employee.ShiftID,
					Date:               currentDate,
					CheckInTime:        currentDate,
					CheckInLat:         0,
					CheckInLong:        0,
					CheckInAddress:     "SYSTEM_GENERATED",
					CheckInImageURL:    "",
					Status:             string(status),
					Notes:              "",
					LateDurationMinute: 0,
					IsSuspicious:       false,
				}
				attendanceRecords = append(attendanceRecords, att)

				currentDate = currentDate.AddDate(0, 0, 1)
			}

			err := s.repo.ApproveRequest(ctx, req.RequestID, req.ApproverID, attendanceRecords, shouldDeduct, leaveRequest.TotalDays)
			if err != nil {
				return err
			}

			notificationType = constants.NotificationTypeApproved
			notificationTitle = "Permintaan Disetujui"
			notificationMessage = "Cuti Anda telah disetujui oleh Admin."
		case constants.LeaveActionReject:
			if req.RejectionReason == "" {
				return apperror.BadRequest("Alasan penolakan wajib diisi")
			}

			err := s.repo.RejectRequest(ctx, req.RequestID, req.ApproverID, req.RejectionReason)
			if err != nil {
				return err
			}

			notificationType = constants.NotificationTypeRejected
			notificationTitle = "Permintaan Ditolak"
			notificationMessage = "Cuti Anda telah ditolak oleh Admin."
		default:
			return apperror.BadRequest("Aksi tidak dikenal")
		}

		// send notification to requester
		go func() {
			_ = s.notification.SendNotification(
				utils.DetachContext(ctx),
				leaveRequest.User.ID,
				string(notificationType),
				notificationTitle,
				notificationMessage,
				leaveRequest.ID,
			)
		}()

		return nil
	})
}

func (s *service) GetList(ctx context.Context, filter *LeaveFilter) ([]LeaveRequestListResponse, *response.Meta, error) {
	requests, total, err := s.repo.FindAllRequests(ctx, filter)
	if err != nil {
		return []LeaveRequestListResponse{}, nil, nil
	}

	if len(requests) == 0 {
		return []LeaveRequestListResponse{}, nil, nil
	}

	var list []LeaveRequestListResponse
	for _, req := range requests {
		empName := "-"
		empNik := "-"
		leaveTypeResp := &master.LookupLeaveTypeResponse{}

		if req.Employee != nil {
			empName = req.Employee.FullName
			empNik = req.Employee.NIK
		}

		if req.LeaveType != nil {
			leaveTypeResp.ID = req.LeaveTypeID
			leaveTypeResp.Name = req.LeaveType.Name
			leaveTypeResp.DefaultQuota = req.LeaveType.DefaultQuota
			leaveTypeResp.IsDeducted = req.LeaveType.IsDeducted
		}

		list = append(list, LeaveRequestListResponse{
			ID:           req.ID,
			StartDate:    req.StartDate,
			EndDate:      req.EndDate,
			Status:       req.Status,
			EmployeeID:   req.EmployeeID,
			EmployeeName: empName,
			EmployeeNIK:  empNik,
			TotalDays:    req.TotalDays,
			LeaveTypeID:  req.LeaveTypeID,
			LeaveType:    leaveTypeResp,
			CreatedAt:    req.CreatedAt,
		})

	}

	meta := response.NewMetaOffset(filter.Page, filter.Limit, total)
	return list, meta, nil
}

func (s *service) GetDetail(ctx context.Context, id, ownerID uint) (*LeaveRequestDetailResponse, error) {
	empName := "-"
	empNik := "-"
	leaveTypeResp := &master.LookupLeaveTypeResponse{}

	detail, err := s.repo.FindRequestByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if ownerID != 0 && detail.UserID != ownerID {
		return nil, gorm.ErrRecordNotFound
	}

	if detail.Employee != nil {
		empName = detail.Employee.FullName
		empNik = detail.Employee.NIK
	}

	if detail.LeaveType != nil {
		leaveTypeResp.ID = detail.LeaveTypeID
		leaveTypeResp.Name = detail.LeaveType.Name
		leaveTypeResp.DefaultQuota = detail.LeaveType.DefaultQuota
		leaveTypeResp.IsDeducted = detail.LeaveType.IsDeducted
	}

	return &LeaveRequestDetailResponse{
		ID:              id,
		StartDate:       detail.StartDate,
		EndDate:         detail.EndDate,
		Status:          detail.Status,
		EmployeeID:      detail.EmployeeID,
		EmployeeName:    empName,
		EmployeeNIK:     empNik,
		LeaveTypeID:     detail.LeaveTypeID,
		LeaveType:       leaveTypeResp,
		TotalDays:       detail.TotalDays,
		Reason:          detail.Reason,
		AttachmentURL:   detail.AttachmentURL,
		RejectionReason: detail.RejectionReason,
		CreatedAt:       detail.CreatedAt,
	}, nil
}

func (s *service) GenerateInitialBalance(ctx context.Context, employeeID uint) error {
	leaveTypes, err := s.repo.FindAllLeaveTypes(ctx)
	if err != nil {
		return err
	}

	currentYear := time.Now().Year()
	var balances []LeaveBalance

	for _, lt := range leaveTypes {
		quota := lt.DefaultQuota

		if lt.Name == "Annual" {
			currentMonth := int(time.Now().Month())
			remainingMonths := 12 - currentMonth + 1
			quota = (lt.DefaultQuota * remainingMonths) / 12
		}

		balances = append(balances, LeaveBalance{
			CompanyID:    utils.GetCompanyIDFromCtx(ctx),
			EmployeeID:  employeeID,
			LeaveTypeID: lt.ID,
			Year:        currentYear,
			QuotaTotal:  quota,
			QuotaUsed:   0,
			QuotaLeft:   quota,
		})
	}

	if len(balances) > 0 {
		if err := s.repo.CreateLeaveBalances(ctx, balances); err != nil {
			return err
		}
	}

	return nil
}

func (s *service) GenerateAnnualBalance(ctx context.Context) error {
	return s.transactionManager.RunInTransaction(ctx, func(ctx context.Context) error {
		tx := utils.GetDBFromContext(ctx, nil)

		currentYear := time.Now().Year()

		var employees []user.Employee
		if err := tx.Find(&employees).Error; err != nil {
			return err
		}

		var leaveTypes []master.LeaveType
		if err := tx.Find(&leaveTypes).Error; err != nil {
			return err
		}

		var newBalances []LeaveBalance

		// This runs from the scheduler without a tenant in the context, so the
		// company has to come from the employee itself.
		for _, emp := range employees {
			for _, lt := range leaveTypes {
				if lt.CompanyID != emp.CompanyID {
					continue
				}

				var count int64
				if err := tx.Model(&LeaveBalance{}).
					Where("employee_id = ? AND leave_type_id = ? AND year = ?", emp.ID, lt.ID, currentYear).
					Count(&count).Error; err != nil {
					return err
				}

				if count == 0 {
					newBalances = append(newBalances, LeaveBalance{
						CompanyID:   emp.CompanyID,
						EmployeeID:  emp.ID,
						LeaveTypeID: lt.ID,
						Year:        currentYear,
						QuotaTotal:  lt.DefaultQuota,
						QuotaUsed:   0,
						QuotaLeft:   lt.DefaultQuota,
					})
				}
			}
		}

		if len(newBalances) > 0 {
			if err := tx.CreateInBatches(newBalances, 100).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *service) Export(ctx context.Context, filter *LeaveFilter) ([]byte, error) {
	// Fetch all data matching filter
	filter.Page = 1
	filter.Limit = 999999
	requests, _, err := s.repo.FindAllRequests(ctx, filter)
	if err != nil {
		return nil, err
	}

	headers := []string{
		"ID", "Nama Karyawan", "NIK", "Tipe Cuti", "Mulai", "Selesai",
		"Total Hari", "Status", "Alasan", "Dibuat Pada",
	}

	var rows [][]interface{}
	for _, req := range requests {
		empName := "-"
		empNik := "-"
		leaveType := "-"

		if req.Employee != nil {
			empName = req.Employee.FullName
			empNik = req.Employee.NIK
		}
		if req.LeaveType != nil {
			leaveType = req.LeaveType.Name
		}

		row := []interface{}{
			req.ID,
			empName,
			empNik,
			leaveType,
			req.StartDate.Format(constants.DefaultTimeFormat),
			req.EndDate.Format(constants.DefaultTimeFormat),
			req.TotalDays,
			req.Status,
			req.Reason,
			req.CreatedAt.Format("2006-01-02 15:04:05"),
		}
		rows = append(rows, row)
	}

	return s.excel.GenerateSimpleExcel("Leaves", headers, rows)
}
