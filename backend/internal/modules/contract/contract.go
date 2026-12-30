package contract

import (
	"context"
	"io"

	"basekarya-backend/internal/modules/user"
)

type NotificationProvider interface {
	SendNotification(ctx context.Context, userID uint,
		Type string,
		Title string,
		Message string,
		relatedID uint) error
	BlastNotification(ctx context.Context, userIDs []uint,
		Type string,
		Title string,
		Message string,
		relatedID uint) error
}

type UserProvider interface {
	FindEmployeeByID(ctx context.Context, id uint) (*user.Employee, error)
	FindApprovalUsers(ctx context.Context, permissionApprovalName string) ([]uint, error)
}

type StorageProvider interface {
	UploadFileByte(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) (string, error)
}
