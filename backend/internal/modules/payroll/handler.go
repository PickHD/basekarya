package payroll

import (
	"basekarya-backend/internal/modules/bpjs"
	"basekarya-backend/internal/modules/tax"
	"errors"
	"fmt"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/logger"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

func (h *Handler) Generate(ctx echo.Context) error {
	var req GenerateRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}
	if err := ctx.Validate(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	resp, err := h.service.GenerateAll(ctx.Request().Context(), &req)
	if err != nil {
		var incomplete *IncompleteTaxYearError
		if errors.As(err, &incomplete) {
			return response.NewResponses[any](ctx, http.StatusConflict, err.Error(), echo.Map{"employees": incomplete.Employees}, err, nil)
		}

		return h.payrollError(ctx, "Generate All Payroll Employees failed", err)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Generate All Payroll Employees Successfully", resp, nil, nil)
}

func (h *Handler) GetList(ctx echo.Context) error {
	filter := h.parseFilter(ctx)

	data, meta, err := h.service.GetList(ctx.Request().Context(), filter)
	if err != nil {
		logger.Errorw("Failed to fetch payroll list: %w", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to fetch payroll list", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Fetch Payroll List Success", data, nil, meta)
}

func (h *Handler) GetDetail(ctx echo.Context) error {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid id", nil, err, nil)
	}

	data, err := h.service.GetDetail(ctx.Request().Context(), uint(id))
	if err != nil {
		logger.Errorw("Failed to fetch detail payroll: %w", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to fetch payroll detail", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Fetch Payroll Detail Success", data, nil, nil)
}

func (h *Handler) DownloadPayslipPDF(ctx echo.Context) error {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid id", nil, err, nil)
	}

	userContext, err := utils.GetUserContext(ctx)
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusInternalServerError, err.Error(), nil, err, nil)
	}

	ownerID := utils.OwnRecordsOnly(userContext, constants.VIEW_PAYROLL)
	pdf, data, err := h.service.GeneratePayslipPDF(ctx.Request().Context(), uint(id), ownerID)
	if err != nil {
		logger.Errorw("Failed to fetch detail payroll: %w", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to fetch payroll detail", nil, err, nil)
	}

	filename := fmt.Sprintf("Payslip-%s-%s.pdf", data.Employee.NIK, data.PeriodDate.Format("Jan2006"))
	ctx.Response().Header().Set("Content-Type", "application/pdf")
	ctx.Response().Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	_, err = pdf.WriteTo(ctx.Response().Writer)
	if err != nil {
		return err
	}
	return nil
}

func (h *Handler) MarkAsPaid(ctx echo.Context) error {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid id", nil, err, nil)
	}

	err = h.service.MarkAsPaid(ctx.Request().Context(), uint(id))
	if err != nil {
		logger.Errorw("Failed to mark as paid payroll: %w", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to mark as paid payroll", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Mark As Paid Payroll Success", nil, nil, nil)
}

func (h *Handler) DeleteDraft(ctx echo.Context) error {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid id", nil, err, nil)
	}

	err = h.service.DeleteDraft(ctx.Request().Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.NewResponses[any](ctx, http.StatusNotFound, "payroll not found", nil, err, nil)
	}
	if err != nil {
		return h.payrollError(ctx, "Failed to delete draft payroll", err)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Delete Draft Payroll Success", nil, nil, nil)
}

// DeleteDrafts deletes the drafts of one month.
func (h *Handler) DeleteDrafts(ctx echo.Context) error {
	var req DeleteDraftsRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}
	if err := ctx.Validate(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	resp, err := h.service.DeleteDrafts(ctx.Request().Context(), &req)
	if err != nil {
		return h.payrollError(ctx, "Failed to delete draft payrolls", err)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Delete Draft Payrolls Success", resp, nil, nil)
}

func (h *Handler) BlastPayslipEmail(ctx echo.Context) error {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid id", nil, err, nil)
	}

	detachedCtx := utils.DetachContext(ctx.Request().Context())
	go func(id uint) {
		err := h.service.BlastPayslipEmail(detachedCtx, id)
		if err != nil {
			logger.Errorf("Failed to send email for payroll %d: %v", id, err)
		} else {
			logger.Infof("Successfully sent payslip email for payroll %d", id)
		}
	}(uint(id))

	return response.NewResponses[any](ctx, http.StatusOK, "Blast Payslip Email Success", nil, nil, nil)
}

func (h *Handler) parseFilter(ctx echo.Context) *PayrollFilter {
	month := int(time.Now().Month())
	year := time.Now().Year()
	page := 1
	limit := 10
	search := ""

	if m := ctx.QueryParam("month"); m != "" {
		fmt.Sscanf(m, "%d", &month)
	}
	if y := ctx.QueryParam("year"); y != "" {
		fmt.Sscanf(y, "%d", &year)
	}
	if p := ctx.QueryParam("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
	}
	if l := ctx.QueryParam("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}
	if s := ctx.QueryParam("search"); s != "" {
		fmt.Sscanf(s, "%s", &search)
	}

	return &PayrollFilter{
		Page:    page,
		Limit:   limit,
		Month:   month,
		Year:    year,
		Keyword: search,
	}
}

// ListTaxOpeningBalances lists every active employee with their opening balance of the year.
func (h *Handler) ListTaxOpeningBalances(ctx echo.Context) error {
	year, err := strconv.Atoi(ctx.QueryParam("year"))
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid year", nil, err, nil)
	}

	list, err := h.service.ListTaxOpeningBalances(ctx.Request().Context(), year)
	if err != nil {
		return h.payrollError(ctx, "Failed to fetch PPh 21 opening balances", err)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Fetch PPh 21 Opening Balances Success", list, nil, nil)
}

func (h *Handler) SaveTaxOpeningBalance(ctx echo.Context) error {
	var req TaxOpeningBalanceRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}
	if err := ctx.Validate(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	if err := h.service.SaveTaxOpeningBalance(ctx.Request().Context(), &req); err != nil {
		return h.payrollError(ctx, "Failed to save PPh 21 opening balance", err)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Save PPh 21 Opening Balance Success", nil, nil, nil)
}

func (h *Handler) DeleteTaxOpeningBalance(ctx echo.Context) error {
	employeeID, err := strconv.ParseUint(ctx.Param("employee_id"), 10, 32)
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid employee id", nil, err, nil)
	}
	year, err := strconv.Atoi(ctx.QueryParam("year"))
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "invalid year", nil, err, nil)
	}

	if err := h.service.DeleteTaxOpeningBalance(ctx.Request().Context(), uint(employeeID), year); err != nil {
		return h.payrollError(ctx, "Failed to delete PPh 21 opening balance", err)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Delete PPh 21 Opening Balance Success", nil, nil, nil)
}

// payrollError tells the user what to correct, and keeps every other error internal.
func (h *Handler) payrollError(ctx echo.Context, message string, err error) error {
	if errors.Is(err, tax.ErrRatesNotFound) || errors.Is(err, bpjs.ErrRatesNotFound) || errors.Is(err, ErrInvalidTaxData) ||
		errors.Is(err, ErrPayrollLocked) {
		return response.NewResponses[any](ctx, http.StatusUnprocessableEntity, err.Error(), nil, err, nil)
	}

	logger.Errorw(message, "error", err)
	return response.NewResponses[any](ctx, http.StatusInternalServerError, message, nil, err, nil)
}
