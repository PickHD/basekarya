package routes

import (
	"basekarya-backend/internal/middleware"
	"basekarya-backend/pkg/constants"

	"github.com/labstack/echo/v4"
)

func (r *Router) SetupBpjsRoutes(e *echo.Group, sub *middleware.SubscriptionMiddleware) {
	g := e.Group("", sub.RequireModule("bpjs"))
	g.GET("/configs", r.container.BpjsHandler.List, r.container.AuthMiddleware.GrantPermission(constants.VIEW_BPJS_CONFIG))
	g.POST("/configs", r.container.BpjsHandler.Create, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_BPJS_CONFIG))
	g.GET("/configs/:id", r.container.BpjsHandler.GetByID, r.container.AuthMiddleware.GrantPermission(constants.VIEW_BPJS_CONFIG))
	g.PUT("/configs/:id", r.container.BpjsHandler.Update, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_BPJS_CONFIG))
	g.DELETE("/configs/:id", r.container.BpjsHandler.Delete, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_BPJS_CONFIG))
}
