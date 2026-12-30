package middleware

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/pkg/constants"
	"basekarya-backend/pkg/response"
	"basekarya-backend/pkg/utils"
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
)

// AccountProvider reports whether an account still exists and may be used.
type AccountProvider interface {
	IsUserActive(ctx context.Context, userID uint) (bool, error)
}

type AuthMiddleware struct {
	jwtProvider *infrastructure.JwtProvider
	accounts    AccountProvider
}

func NewAuthMiddleware(jwtProvider *infrastructure.JwtProvider, accounts AccountProvider) *AuthMiddleware {
	return &AuthMiddleware{
		jwtProvider: jwtProvider,
		accounts:    accounts,
	}
}

func (m *AuthMiddleware) VerifyToken(next echo.HandlerFunc) echo.HandlerFunc {
	return func(ctx echo.Context) error {
		var tokenString string

		authHeader := ctx.Request().Header.Get("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenString = parts[1]
			}
		}

		if tokenString == "" && ctx.Path() == "/api/v1/ws" {
			tokenString = ctx.QueryParam("token")
		}

		if tokenString == "" {
			return response.NewResponses[any](ctx, http.StatusUnauthorized, "Sesi Anda tidak valid. Silakan login kembali.", nil, nil, nil)
		}

		claims, err := m.jwtProvider.ValidateToken(tokenString)
		if err != nil {
			return response.NewResponses[any](ctx, http.StatusUnauthorized, "Sesi Anda sudah berakhir. Silakan login kembali.", nil, err, nil)
		}

		// A token outlives the account: it stays valid after the account is deactivated or deleted.
		active, err := m.accounts.IsUserActive(ctx.Request().Context(), claims.UserID)
		if err != nil {
			return response.NewResponses[any](ctx, http.StatusInternalServerError, "failed to verify account", nil, err, nil)
		}
		if !active {
			return response.NewResponses[any](ctx, http.StatusUnauthorized, "Akun Anda sudah tidak aktif", nil, nil, nil)
		}

		ctx.Set("user", claims)

		stdCtx := context.WithValue(ctx.Request().Context(), constants.CompanyIDContextKey, claims.CompanyID)
		stdCtx = context.WithValue(stdCtx, constants.IsPlatformAdminContextKey, claims.IsPlatformAdmin)
		stdCtx = context.WithValue(stdCtx, constants.UserIDContextKey, claims.UserID)
		ctx.SetRequest(ctx.Request().WithContext(stdCtx))

		return next(ctx)
	}
}

func (m *AuthMiddleware) GrantPermission(permission string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			userContext, err := utils.GetUserContext(ctx)
			if err != nil {
				return response.NewResponses[any](ctx, http.StatusInternalServerError, err.Error(), nil, err, nil)
			}

			if userContext.IsPlatformAdmin {
				return next(ctx)
			}

			if !slices.Contains(userContext.Permissions, permission) {
				return response.NewResponses[any](ctx, http.StatusForbidden, "Anda tidak punya akses ke fitur ini", nil, nil, nil)
			}

			return next(ctx)
		}
	}
}

func (m *AuthMiddleware) GrantAnyPermission(permissions ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			userContext, err := utils.GetUserContext(ctx)
			if err != nil {
				return response.NewResponses[any](ctx, http.StatusInternalServerError, "failed to get user context", nil, err, nil)
			}

			if userContext.IsPlatformAdmin {
				return next(ctx)
			}

			hasPermission := false
			for _, p := range permissions {
				if slices.Contains(userContext.Permissions, p) {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				return response.NewResponses[any](ctx, http.StatusForbidden, "Anda tidak punya akses ke fitur ini", nil, nil, nil)
			}

			return next(ctx)
		}
	}
}

func RequirePlatformAdmin(authMW *AuthMiddleware) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			userContext, err := utils.GetUserContext(ctx)
			if err != nil {
				return response.NewResponses[any](ctx, http.StatusInternalServerError, err.Error(), nil, err, nil)
			}

			if !userContext.IsPlatformAdmin {
				return response.NewResponses[any](ctx, http.StatusForbidden, "Fitur ini hanya untuk admin platform", nil, nil, nil)
			}

			return next(ctx)
		}
	}
}
