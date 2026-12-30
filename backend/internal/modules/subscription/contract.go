package subscription

import (
	"basekarya-backend/internal/modules/rbac"
	"context"
	"mime/multipart"
)

type RoleProvider interface {
	FindPermissionIDsByGroupNames(ctx context.Context, groupNames []string) ([]uint, error)
	FindRolesByCompanyID(ctx context.Context, companyID uint) ([]rbac.Role, error)
	AssignPermissions(ctx context.Context, roleID uint, permissionIDs []uint, companyID uint) error
}

type CacheProvider interface {
	Del(ctx context.Context, key string) error
}

type UserProvider interface {
	ForceResetPasswordByCompanyID(ctx context.Context, companyID uint) error
}

type StorageProvider interface {
	UploadFileMultipart(ctx context.Context, file *multipart.FileHeader, objectName string) (string, error)
}
