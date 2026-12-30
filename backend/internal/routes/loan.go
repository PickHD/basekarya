package routes

import (
	"basekarya-backend/internal/middleware"
	"basekarya-backend/pkg/constants"

	"github.com/labstack/echo/v4"
)

func (r *Router) SetupLoanRoutes(e *echo.Group, sub *middleware.SubscriptionMiddleware) {
	g := e.Group("", sub.RequireModule("loan"))
	g.GET("", r.container.LoanHandler.GetAll, r.container.AuthMiddleware.GrantAnyPermission(constants.VIEW_LOAN, constants.VIEW_SELF_LOAN))
	g.GET("/:id", r.container.LoanHandler.GetDetail, r.container.AuthMiddleware.GrantAnyPermission(constants.VIEW_LOAN, constants.VIEW_SELF_LOAN))
	g.POST("", r.container.LoanHandler.Create, r.container.AuthMiddleware.GrantPermission(constants.CREATE_LOAN))
	g.PUT("/:id/action", r.container.LoanHandler.ProcessAction, r.container.AuthMiddleware.GrantPermission(constants.APPROVAL_LOAN))
	g.GET("/export", r.container.LoanHandler.Export, r.container.AuthMiddleware.GrantPermission(constants.EXPORT_LOAN))
}
