package routes

import (
	"basekarya-backend/internal/middleware"
	"basekarya-backend/pkg/constants"

	"github.com/labstack/echo/v4"
)

func (r *Router) SetupTaxRoutes(e *echo.Group, sub *middleware.SubscriptionMiddleware) {
	g := e.Group("", sub.RequireModule("tax"))
	g.GET("/ter-brackets", r.container.TaxHandler.ListTERBrackets, r.container.AuthMiddleware.GrantPermission(constants.VIEW_TAX_CONFIG))
	g.POST("/ter-brackets", r.container.TaxHandler.CreateTERBracket, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_TAX_CONFIG))
	g.GET("/ter-brackets/:id", r.container.TaxHandler.GetTERBracketByID, r.container.AuthMiddleware.GrantPermission(constants.VIEW_TAX_CONFIG))
	g.PUT("/ter-brackets/:id", r.container.TaxHandler.UpdateTERBracket, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_TAX_CONFIG))
	g.DELETE("/ter-brackets/:id", r.container.TaxHandler.DeleteTERBracket, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_TAX_CONFIG))
	g.GET("/ptkp-configs", r.container.TaxHandler.ListPTKPConfigs, r.container.AuthMiddleware.GrantPermission(constants.VIEW_TAX_CONFIG))
	g.POST("/ptkp-configs", r.container.TaxHandler.CreatePTKPConfig, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_TAX_CONFIG))
	g.PUT("/ptkp-configs/:id", r.container.TaxHandler.UpdatePTKPConfig, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_TAX_CONFIG))
	g.DELETE("/ptkp-configs/:id", r.container.TaxHandler.DeletePTKPConfig, r.container.AuthMiddleware.GrantPermission(constants.MANAGE_TAX_CONFIG))
}
