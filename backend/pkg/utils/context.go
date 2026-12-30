package utils

import (
	"basekarya-backend/internal/infrastructure"
	"basekarya-backend/pkg/apperror"
	"basekarya-backend/pkg/constants"
	"context"
	"slices"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetUserContext(ctx echo.Context) (*infrastructure.MyClaims, error) {
	userContext := ctx.Get("user")
	if claims, ok := userContext.(*infrastructure.MyClaims); ok {
		return claims, nil
	}
	return nil, apperror.Unauthorized("Sesi Anda tidak valid. Silakan login kembali.")
}

// OwnRecordsOnly returns the ID of a user who may see only their own records, or 0 when any of
// the permissions lets them see the records of everyone in the company.
func OwnRecordsOnly(claims *infrastructure.MyClaims, permissions ...string) uint {
	if claims.IsPlatformAdmin {
		return 0
	}
	for _, permission := range permissions {
		if slices.Contains(claims.Permissions, permission) {
			return 0
		}
	}
	return claims.UserID
}

func GetDBFromContext(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(constants.TxContextKey).(*gorm.DB); ok {
		return tx
	}
	return defaultDB
}

func GetCompanyIDFromCtx(ctx context.Context) uint {
	if v, ok := ctx.Value(constants.CompanyIDContextKey).(uint); ok {
		return v
	}
	return 0
}

func GetUserIDFromCtx(ctx context.Context) uint {
	if v, ok := ctx.Value(constants.UserIDContextKey).(uint); ok {
		return v
	}
	return 0
}

func IsPlatformAdminFromCtx(ctx context.Context) bool {
	if v, ok := ctx.Value(constants.IsPlatformAdminContextKey).(bool); ok {
		return v
	}
	return false
}

func TenantScope(ctx context.Context, db *gorm.DB) *gorm.DB {
	if IsPlatformAdminFromCtx(ctx) {
		return db
	}
	companyID := GetCompanyIDFromCtx(ctx)
	if companyID == 0 {
		return db
	}

	tableName := db.Statement.Table
	if tableName == "" && db.Statement.Model != nil {
		if err := db.Statement.Parse(db.Statement.Model); err == nil {
			tableName = db.Statement.Table
		}
	}

	if tableName != "" {
		return db.Where(tableName+".company_id = ?", companyID)
	}
	return db.Where("company_id = ?", companyID)
}

// TenantCacheID returns the tenant ID to use in cache keys. It mirrors
// TenantScope: callers that see unfiltered data all share tenant 0.
func TenantCacheID(ctx context.Context) uint {
	if IsPlatformAdminFromCtx(ctx) {
		return 0
	}
	return GetCompanyIDFromCtx(ctx)
}

// DetachContext returns a new context with tenant values preserved but
// without any transaction reference. Use this when spawning goroutines
// that need to perform DB operations independently of the parent transaction.
func DetachContext(ctx context.Context) context.Context {
	detached := context.Background()
	detached = context.WithValue(detached, constants.CompanyIDContextKey, GetCompanyIDFromCtx(ctx))
	detached = context.WithValue(detached, constants.IsPlatformAdminContextKey, IsPlatformAdminFromCtx(ctx))
	detached = context.WithValue(detached, constants.UserIDContextKey, GetUserIDFromCtx(ctx))
	return detached
}
