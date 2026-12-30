package routes

import (
	"basekarya-backend/internal/middleware"
	"basekarya-backend/pkg/constants"

	"github.com/labstack/echo/v4"
)

func (r *Router) SetupOvertimeRoutes(e *echo.Group, sub *middleware.SubscriptionMiddleware) {
	g := e.Group("", sub.RequireModule("overtime"))
	g.GET("", r.container.OvertimeHandler.GetAll, r.container.AuthMiddleware.GrantAnyPermission(constants.VIEW_OVERTIME, constants.VIEW_SELF_OVERTIME))
	g.GET("/export", r.container.OvertimeHandler.Export, r.container.AuthMiddleware.GrantPermission(constants.EXPORT_OVERTIME))
	g.POST("", r.container.OvertimeHandler.Create, r.container.AuthMiddleware.GrantPermission(constants.CREATE_OVERTIME))
	g.GET("/:id", r.container.OvertimeHandler.GetDetail, r.container.AuthMiddleware.GrantAnyPermission(constants.VIEW_OVERTIME, constants.VIEW_SELF_OVERTIME))
	g.PUT("/:id/action", r.container.OvertimeHandler.ProcessAction, r.container.AuthMiddleware.GrantPermission(constants.APPROVAL_OVERTIME))
}
