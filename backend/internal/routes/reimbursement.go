package routes

import (
	"basekarya-backend/internal/middleware"
	"basekarya-backend/pkg/constants"

	"github.com/labstack/echo/v4"
)

func (r *Router) SetupReimbursementRoutes(e *echo.Group, sub *middleware.SubscriptionMiddleware) {
	g := e.Group("", sub.RequireModule("reimbursement"))
	g.GET("", r.container.ReimbursementHandler.GetAll, r.container.AuthMiddleware.GrantAnyPermission(constants.VIEW_REIMBURSEMENT, constants.VIEW_SELF_REIMBURSEMENT))
	g.GET("/export", r.container.ReimbursementHandler.Export, r.container.AuthMiddleware.GrantPermission(constants.EXPORT_REIMBURSEMENT))
	g.POST("", r.container.ReimbursementHandler.Create, r.container.AuthMiddleware.GrantPermission(constants.CREATE_REIMBURSEMENT))
	g.GET("/:id", r.container.ReimbursementHandler.GetDetail, r.container.AuthMiddleware.GrantAnyPermission(constants.VIEW_REIMBURSEMENT, constants.VIEW_SELF_REIMBURSEMENT))
	g.PUT("/:id/action", r.container.ReimbursementHandler.ProcessAction, r.container.AuthMiddleware.GrantPermission(constants.APPROVAL_REIMBURSEMENT))
}
