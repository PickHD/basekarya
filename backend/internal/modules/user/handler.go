package user

import (
	"errors"
	"fmt"
	"basekarya-backend/pkg/logger"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

func (h *Handler) GetProfile(ctx echo.Context) error {
	userContext, err := utils.GetUserContext(ctx)
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusUnauthorized, "Unauthorized", nil, err, nil)
	}

	user, err := h.service.GetProfile(userContext.UserID)
	if err != nil {
		logger.Errorw("Get profile failed: ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to get profile", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Success get profile", user, nil, nil)
}

func (h *Handler) UpdateProfile(ctx echo.Context) error {
	userContext, err := utils.GetUserContext(ctx)
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusUnauthorized, "Unauthorized", nil, err, nil)
	}

	var req UpdateProfileRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	if err := ctx.Validate(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	file, err := ctx.FormFile("photo")
	if err != nil && err != http.ErrMissingFile {
		file = nil
	}
	if file != nil && file.Size > 5<<20 {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "File size exceeds 5MB limit", nil, nil, nil)
	}

	err = h.service.UpdateProfile(ctx.Request().Context(), userContext.UserID, &req, file)
	if err != nil {
		logger.Errorw("Update profile failed : ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to update profile", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Update profile successfully", nil, nil, nil)
}

func (h *Handler) ChangePassword(ctx echo.Context) error {
	userContext, err := utils.GetUserContext(ctx)
	if err != nil {
		return response.NewResponses[any](ctx, http.StatusUnauthorized, "Unauthorized", nil, err, nil)
	}

	var req ChangePasswordRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	if err := ctx.Validate(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	err = h.service.ChangePassword(ctx.Request().Context(), userContext.UserID, &req)
	if err != nil {
		logger.Errorw("Change password failed : ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to change password", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Password changed successfully", nil, nil, nil)
}

func (h *Handler) GetAllEmployees(ctx echo.Context) error {
	page := 1
	limit := 10
	search := ctx.QueryParam("search")

	if p := ctx.QueryParam("page"); p != "" {
		fmt.Sscanf(p, "%d", &page)
	}
	if l := ctx.QueryParam("limit"); l != "" {
		fmt.Sscanf(l, "%d", &limit)
	}

	data, meta, err := h.service.GetAllEmployees(ctx.Request().Context(), page, limit, search)
	if err != nil {
		logger.Errorw("Get All Employees failed: ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to get all employees", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Success get all employees", data, nil, meta)
}

// isInvalidEmployee reports whether the caller can fix the error by correcting the request.
func isInvalidEmployee(err error) bool {
	return errors.Is(err, ErrInvalidEmploymentDate) ||
		errors.Is(err, ErrRoleNotFound) ||
		errors.Is(err, ErrDepartmentNotFound) ||
		errors.Is(err, ErrShiftNotFound)
}

func (h *Handler) CreateEmployee(ctx echo.Context) error {
	var req CreateEmployeeRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	if err := ctx.Validate(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	result, err := h.service.CreateEmployee(ctx.Request().Context(), &req)
	if isInvalidEmployee(err) {
		return response.NewResponses[any](ctx, http.StatusBadRequest, err.Error(), nil, err, nil)
	}
	if err != nil {
		logger.Errorw("failed to create employee: ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to create employee", nil, err, nil)
	}

	return response.NewResponses(ctx, http.StatusCreated, "Employee created successfully", result, nil, nil)
}

func (h *Handler) UpdateEmployee(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var req UpdateEmployeeRequest
	if err := ctx.Bind(&req); err != nil {
		return response.NewResponses[any](ctx, http.StatusBadRequest, "Invalid Request", nil, err, nil)
	}

	err := h.service.UpdateEmployee(ctx.Request().Context(), uint(id), &req)
	if isInvalidEmployee(err) {
		return response.NewResponses[any](ctx, http.StatusBadRequest, err.Error(), nil, err, nil)
	}
	if err != nil {
		logger.Errorw("failed to update employee: ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to update", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Employee updated successfully", nil, nil, nil)
}

func (h *Handler) DeleteEmployee(ctx echo.Context) error {
	id, _ := strconv.Atoi(ctx.Param("id"))
	err := h.service.DeleteEmployee(ctx.Request().Context(), uint(id))
	if err != nil {
		logger.Errorw("failed to delete employee: ", err)

		return response.NewResponses[any](ctx, http.StatusInternalServerError, "Failed to delete", nil, err, nil)
	}

	return response.NewResponses[any](ctx, http.StatusOK, "Employee deleted successfully", nil, nil, nil)
}
